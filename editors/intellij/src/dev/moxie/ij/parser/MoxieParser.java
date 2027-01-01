package dev.moxie.ij.parser;

import com.intellij.lang.ASTNode;
import com.intellij.lang.PsiBuilder;
import com.intellij.lang.PsiParser;
import com.intellij.psi.tree.IElementType;
import dev.moxie.ij.lexer.MoxieTokenType;
import dev.moxie.ij.lexer.MoxieTokens;
import dev.moxie.ij.psi.MoxieElementTypes;
import org.jetbrains.annotations.NotNull;

import static dev.moxie.ij.lexer.MoxieTokens.*;
import static dev.moxie.ij.psi.MoxieElementTypes.*;

/**
 * Tolerant structural parser for Moxie.
 *
 * <p>It builds the declaration skeleton with real structure - package, imports,
 * type/var/const/enum declarations, function signatures with receivers,
 * parameters and results, and the control-flow statements (if, for, range,
 * switch, select with their clauses) - and keeps statement bodies as their own
 * nodes without modelling every expression. That is what the IDE features that
 * matter day to day need: structure view, folding, brace matching, go-to-symbol
 * within a file, and a tree to hang annotations on.
 *
 * <p>It never fails: an unrecognised token becomes an error node and parsing
 * resumes at the next statement boundary.
 */
public final class MoxieParser implements PsiParser {

    @Override
    public @NotNull ASTNode parse(@NotNull IElementType root, @NotNull PsiBuilder b) {
        PsiBuilder.Marker file = b.mark();
        parseFile(b);
        file.done(root);
        return b.getTreeBuilt();
    }

    private void parseFile(PsiBuilder b) {
        while (!b.eof()) {
            IElementType t = b.getTokenType();
            if (t == PACKAGE) {
                parsePackage(b);
            } else if (t == IMPORT) {
                parseImport(b);
            } else if (t == FUNC) {
                parseFunc(b, true);
            } else if (t == TYPE) {
                parseTypeDecl(b);
            } else if (t == VAR) {
                parseVarLike(b, VAR_DECL);
            } else if (t == CONST) {
                parseVarLike(b, CONST_DECL);
            } else if (t == ENUM) {
                parseEnum(b);
            } else if (b.getTokenType() == IDENTIFIER && typedBindingAhead(b)) {
                parseTypedBinding(b);
            } else if (b.getTokenType() == IDENTIFIER && lookAhead(b, 1) == ASSIGN) {
                parseBinding(b);
            } else {
                // Stray token at top level: consume it as an error so the next
                // declaration still parses.
                b.advanceLexer();
            }
        }
    }

    /**
     * Parses `name = value`. The value's own type is a type: in
     * `LevelSpecs = []LevelSpec{{...}}` the `LevelSpec` inside the brackets is
     * a type position, and leaving it unparsed made it plain text.
     */
    private void parseBinding(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        PsiBuilder.Marker n = b.mark();
        b.advanceLexer();
        n.done(NAME_DECL);
        if (b.getTokenType() == ASSIGN) {
            b.advanceLexer();
            parseValueType(b);
        }
        while (!b.eof() && b.getTokenType() != SEMI && !lineBreakBefore(b)) {
            b.advanceLexer();
        }
        m.done(MoxieElementTypes.VALUE_SPEC);
    }

    /**
     * Marks the type at the head of a composite literal value - `[]T{a}`, `[N]T{a}`,
     * `map[K]V{a}`, `T{a}` - and leaves the braces and their contents alone.
     */
    /**
     * `Type{key: value, ...}` after the type has been parsed.
     *
     * <p>A balanced skip used to stand here, which left every key and every func
     * literal inside a literal as a flat token: a key could only be told from a field
     * by reading the document, and a parameter of a func literal had no PARAM node.
     *
     * <p>The parse is conservative on purpose. Each entry is one recognised shape -
     * a func literal, a nested literal, a call, or a single token - and anything the
     * shapes do not cover abandons the rest of the literal to a balanced skip, so an
     * unfamiliar construct costs the literal's detail rather than the file's parse.
     */
    private void parseCompositeLit(PsiBuilder b) {
        if (b.getTokenType() != LBRACE) {
            return;
        }
        PsiBuilder.Marker m = b.mark();
        b.advanceLexer();
        boolean bailed = false;
        while (!b.eof() && b.getTokenType() != RBRACE) {
            if (b.getTokenType() == IDENTIFIER && lookAhead(b, 1) == COLON) {
                PsiBuilder.Marker key = b.mark();
                b.advanceLexer();
                key.done(NAME_DECL);
                b.advanceLexer();
            }
            if (!parseLiteralExpr(b)) {
                bailed = true;
                break;
            }
            if (b.getTokenType() == COMMA) {
                b.advanceLexer();
                continue;
            }
            if (b.getTokenType() != RBRACE) {
                bailed = true;
            }
            break;
        }
        if (bailed) {
            skipBalanced(b, LBRACE, RBRACE);
        } else {
            expect(b, RBRACE, "expected '}'");
        }
        m.done(COMPOSITE_LIT);
    }

    /** One value inside a literal. True when it was consumed and understood. */
    private boolean parseLiteralExpr(PsiBuilder b) {
        IElementType t = b.getTokenType();
        if (t == FUNC) {
            parseFuncLitExpr(b);
            return true;
        }
        if (t == IDENTIFIER) {
            if (lookAhead(b, 1) == LBRACE) {
                parseType(b);
                parseCompositeLit(b);
                return true;
            }
            if (lookAhead(b, 1) == LPAREN) {
                b.advanceLexer();
                skipBalanced(b, LPAREN, RPAREN);
                return true;
            }
            b.advanceLexer();
            while (b.getTokenType() == DOT) {
                b.advanceLexer();
                if (b.getTokenType() == IDENTIFIER) {
                    b.advanceLexer();
                }
            }
            return true;
        }
        if (t == LBRACK || t == MAP || isTypeStart(t)) {
            if (lookAhead(b, 1) != LBRACE && lookAhead(b, 1) != LBRACK) {
                return false;
            }
            parseType(b);
            if (b.getTokenType() == LBRACE) {
                parseCompositeLit(b);
            }
            return true;
        }
        if (t == LBRACE) {
            skipBalanced(b, LBRACE, RBRACE);
            return true;
        }
        return false;
    }

    /** `func(params) results { body }` as a value. */
    private void parseFuncLitExpr(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        b.advanceLexer();
        if (b.getTokenType() == LPAREN) {
            parseParams(b);
        }
        if (b.getTokenType() == LPAREN) {
            parseResults(b);
        }
        if (b.getTokenType() == LBRACE) {
            parseBlock(b);
        }
        m.done(FUNC_LIT);
    }

    /**
     * `return` and its values. A returned composite literal used to be skipped as a
     * statement, so its braces hid every key and func literal inside it; the values
     * are parsed now, with the same conservative shapes as a literal entry.
     */
    private void parseReturn(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        b.advanceLexer();
        while (!b.eof() && b.getTokenType() != SEMI && b.getTokenType() != RBRACE) {
            if (!parseLiteralExpr(b)) {
                b.advanceLexer();
            }
            if (b.getTokenType() == COMMA) {
                b.advanceLexer();
                continue;
            }
            break;
        }
        m.done(RETURN_STMT);
    }

    private void parseValueType(PsiBuilder b) {
        IElementType t = b.getTokenType();
        // `Main = &Logger{}` at package scope: the same addressed-literal shape the
        // statement path handles, and without it the type drew as plain text.
        if (t == AND && lookAhead(b, 1) == IDENTIFIER && lookAhead(b, 2) == LBRACE) {
            b.advanceLexer();
            parseType(b);
            parseCompositeLit(b);
            return;
        }
        if (t == LBRACK || t == MAP) {
            parseType(b);
            parseCompositeLit(b);
            return;
        }
        if (isTypeStart(t) && (lookAhead(b, 1) == LBRACE || lookAhead(b, 1) == LBRACK)) {
            parseType(b);
            parseCompositeLit(b);
        }
    }

    /**
     * True for `name Type = value` on one line - a package-scope binding that
     * states its type. `_ codec.Envelope = (*T)(nil)` is the interface assertion
     * idiom, and it is a binding with a type, not a declaration keyword.
     */
    private boolean typedBindingAhead(PsiBuilder b) {
        IElementType next = lookAhead(b, 1);
        return b.getTokenType() == IDENTIFIER && isTypeStart(next) && !newlineAhead(b, 1);
    }

    /**
     * True when the group at the cursor closes and a second group opens
     * immediately, which is a conversion: `(*T)(nil)`, `(T)(x)`.
     */
    private boolean parenThenParen(PsiBuilder b) {
        int depth = 0;
        for (int i = 0; i < 512; i++) {
            IElementType t = b.rawLookup(i);
            if (t == null) return false;
            if (t == com.intellij.psi.TokenType.WHITE_SPACE) continue;
            if (t == LPAREN) {
                depth++;
                continue;
            }
            if (t == RPAREN) {
                depth--;
                if (depth != 0) continue;
                for (int j = i + 1; j < 512; j++) {
                    IElementType u = b.rawLookup(j);
                    if (u == null) return false;
                    if (u == com.intellij.psi.TokenType.WHITE_SPACE) continue;
                    return u == LPAREN;
                }
                return false;
            }
        }
        return false;
    }

    /**
     * Parses `name Type = value`, marking the type and, when the value is a
     * conversion, the type it converts from: `(*T)(nil)` has two type positions
     * and both are types.
     */
    private void parseTypedBinding(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        PsiBuilder.Marker n = b.mark();
        b.advanceLexer();
        n.done(NAME_DECL);
        parseType(b);
        if (b.getTokenType() == ASSIGN) {
            b.advanceLexer();
            if (b.getTokenType() == LPAREN) {
                if (parenThenParen(b)) {
                    // `(*T)(nil)`: the first group is a type, the second is the
                    // converted value.
                    b.advanceLexer();
                    parseType(b);
                    expect(b, RPAREN, "expected ')'");
                    skipBalanced(b, LPAREN, RPAREN);
                } else {
                    // A plain parenthesised value: `(1 << 4)`. Not a type.
                    skipBalanced(b, LPAREN, RPAREN);
                }
            }
            // A bare value is not a type: `Writer io.Writer = os.Stderr` had
            // `os.Stderr` marked as a TYPE_EXPR because any type-shaped token was
            // parsed as the value's type, and the qualifier then drew as a type.
            // Only the conversion form `(T)(v)` has a type in the value, and that
            // branch is above.
        }
        // Consume whatever is left on the line so the next declaration starts
        // clean.
        while (!b.eof() && b.getTokenType() != SEMI && !lineBreakBefore(b)) {
            b.advanceLexer();
        }
        m.done(MoxieElementTypes.VALUE_SPEC);
    }

    private void parsePackage(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        b.advanceLexer();
        if (b.getTokenType() == IDENTIFIER) {
            PsiBuilder.Marker n = b.mark();
            b.advanceLexer();
            n.done(NAME_DECL);
        } else {
            if (!b.eof()) {
                b.error("expected package name");
            }
        }
        m.done(PACKAGE_CLAUSE);
    }

    private void parseImport(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        b.advanceLexer();
        if (b.getTokenType() == LPAREN) {
            b.advanceLexer();
            while (!b.eof() && b.getTokenType() != RPAREN) {
                importSpec(b);
            }
            expect(b, RPAREN, "expected ')'");
        } else {
            importSpec(b);
        }
        m.done(IMPORT_DECL);
    }

    private void importSpec(PsiBuilder b) {
        if (b.getTokenType() == STRING_LITERAL || b.getTokenType() == IDENTIFIER
                || b.getTokenType() == DOT) {
            PsiBuilder.Marker s = b.mark();
            while (!b.eof() && b.getTokenType() != SEMI && b.getTokenType() != RPAREN
                    && b.getTokenType() != STRING_LITERAL) {
                b.advanceLexer();
            }
            if (b.getTokenType() == STRING_LITERAL) b.advanceLexer();
            s.done(IMPORT_SPEC);
        } else {
            b.advanceLexer();
        }
        if (b.getTokenType() == SEMI) b.advanceLexer();
    }

    private void parseTypeDecl(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        b.advanceLexer();
        if (b.getTokenType() == LPAREN) {
            b.advanceLexer();
            while (!b.eof() && b.getTokenType() != RPAREN) {
                typeSpec(b);
            }
            expect(b, RPAREN, "expected ')'");
        } else {
            typeSpec(b);
        }
        m.done(TYPE_DECL);
    }

    private void typeSpec(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        // A declared type may be named after a predeclared one - src/builtin
        // lists `type bool`, src/syscall/types_linux names widths - so the name
        // is any token here, not only an identifier.
        if (!b.eof() && b.getTokenType() != LBRACK && b.getTokenType() != ASSIGN) {
            PsiBuilder.Marker n = b.mark();
            b.advanceLexer();
            n.done(NAME_DECL);
        } else {
            if (!b.eof()) {
                b.error("expected type name");
            }
        }
        if (b.getTokenType() == ASSIGN) b.advanceLexer(); // alias
        parseType(b);
        m.done(TYPE_SPEC);
        if (b.getTokenType() == SEMI) b.advanceLexer();
    }

    private void parseVarLike(PsiBuilder b, IElementType kind) {
        PsiBuilder.Marker m = b.mark();
        b.advanceLexer();
        if (b.getTokenType() == LPAREN) {
            b.advanceLexer();
            while (!b.eof() && b.getTokenType() != RPAREN) {
                valueSpec(b);
            }
            expect(b, RPAREN, "expected ')'");
        } else {
            valueSpec(b);
        }
        m.done(kind);
    }

    private void valueSpec(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        while (b.getTokenType() == IDENTIFIER) {
            PsiBuilder.Marker n = b.mark();
            b.advanceLexer();
            n.done(NAME_DECL);
            if (b.getTokenType() == COMMA) {
                b.advanceLexer();
            } else {
                break;
            }
        }
        if (b.getTokenType() != ASSIGN && b.getTokenType() != SEMI && b.getTokenType() != RPAREN) {
            parseType(b);
        }
        if (b.getTokenType() == ASSIGN) {
            b.advanceLexer();
            skipUntilSpecEnd(b);
        } else {
            skipUntilSpecEnd(b);
        }
        m.done(VALUE_SPEC);
        if (b.getTokenType() == SEMI) b.advanceLexer();
    }

    /** Moxie's positional constant block: enum ( a = iota // ... ). */
    private void parseEnum(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        b.advanceLexer();
        if (b.getTokenType() == LPAREN) {
            b.advanceLexer();
            while (!b.eof() && b.getTokenType() != RPAREN) {
                PsiBuilder.Marker e = b.mark();
                if (b.getTokenType() == IDENTIFIER) {
                    PsiBuilder.Marker n = b.mark();
                    b.advanceLexer();
                    n.done(NAME_DECL);
                }
                skipUntilSpecEnd(b);
                e.done(ENUM_ENTRY);
                if (b.getTokenType() == SEMI) b.advanceLexer();
            }
            expect(b, RPAREN, "expected ')'");
        } else {
            if (!b.eof()) {
                b.error("expected '(' after enum");
            }
        }
        m.done(ENUM_DECL);
    }

    private void parseFunc(PsiBuilder b, boolean declaration) {
        PsiBuilder.Marker m = b.mark();
        b.advanceLexer();
        // Receiver: (r *T) directly after func, before the name. A receiver
        // group is the only parenthesised thing a func can be followed by and
        // still have a name, so the lookahead after the group is what decides.
        if (b.getTokenType() == LPAREN && receiverAhead(b)) {
            // Parsed as a parameter list, not skipped: skipping left the
            // receiver's type with no TYPE_EXPR around it, so `(he *headerError)`
            // had a name and no type as far as the colouring was concerned.
            PsiBuilder.Marker r = b.mark();
            parseParams(b);
            r.done(RECEIVER);
        }
        // At package scope a func always declares, and its name is whatever
        // token sits there - `func (a *ints) len()` is legal, and `len` is a
        // builtin token class, so "identifier" is the wrong test for a name. In
        // expression position there may be no name at all: `func(w io.Writer)`.
        boolean literal = false;
        if (declaration) {
            if (b.getTokenType() != LPAREN && !b.eof()) {
                PsiBuilder.Marker n = b.mark();
                b.advanceLexer();
                n.done(NAME_DECL);
            }
        } else if (b.getTokenType() != IDENTIFIER) {
            literal = true;
        } else {
            PsiBuilder.Marker n = b.mark();
            b.advanceLexer();
            n.done(NAME_DECL);
        }
        // Generic type parameters sit between the name and the parameter list.
        if (b.getTokenType() == LBRACK) {
            skipBalanced(b, LBRACK, RBRACK);
        }
        if (b.getTokenType() == LPAREN) {
            parseParams(b);
        }
        parseResults(b);
        if (b.getTokenType() == LBRACE) {
            parseBlock(b);
        } else if (!b.eof() && b.getTokenType() != SEMI && !startsDeclaration(b.getTokenType())) {
            // The head ran out without opening a block. Either the declaration
            // has no body (legal at package scope) or the skeleton did not model
            // this head. Recover to the next declaration boundary instead of
            // marking the file: this parser feeds the structure view, folding,
            // brace matching and the type colouring, and a false red line on
            // valid code costs more than a missing outline entry.
            skipToNextDeclaration(b);
        }
        m.done(literal ? FUNC_LIT : FUNC_DECL);
    }

    /**
     * True when the parenthesis at the cursor closes and an identifier follows:
     * that is a receiver group with the function name after it. `func(a int32)`
     * is a parameter list, because what follows the group is a result list or a
     * brace.
     */
    private boolean receiverAhead(PsiBuilder b) {
        int depth = 0;
        for (int i = 0; i < 256; i++) {
            IElementType t = b.rawLookup(i);
            if (t == null) return false;
            if (t == com.intellij.psi.TokenType.WHITE_SPACE) continue;
            if (t == LPAREN) {
                depth++;
            } else if (t == RPAREN) {
                depth--;
                if (depth == 0) {
                    int j = i + 1;
                    while (b.rawLookup(j) == com.intellij.psi.TokenType.WHITE_SPACE) j++;
                    return b.rawLookup(j) == IDENTIFIER;
                }
            }
        }
        return false;
    }

    /**
     * A receiver is a parenthesised single parameter with a name and a type,
     * and it is followed by the function name. A parameter list is followed by
     * the name too, so the discriminating detail is that a receiver has no
     * comma and no result list. This is a heuristic and it only decides how the
     * first parenthesis is labelled.
     */
    private boolean looksLikeReceiver(PsiBuilder b) {
        int i = 1;
        int commas = 0;
        while (true) {
            IElementType t = b.rawLookup(i);
            if (t == null || t == RPAREN) break;
            if (t == COMMA) commas++;
            if (t == LPAREN) return false;
            i++;
        }
        return commas == 0;
    }

    private void parseParams(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        expect(b, LPAREN, "expected '('");
        while (!b.eof() && b.getTokenType() != RPAREN) {
            PsiBuilder.Marker p = b.mark();
            boolean named = false;
            while (nameThenType(b)) {
                named = true;
                PsiBuilder.Marker n = b.mark();
                b.advanceLexer();
                n.done(NAME_DECL);
                if (b.getTokenType() == COMMA) {
                    b.advanceLexer();
                } else {
                    break;
                }
            }
            if (b.getTokenType() != RPAREN && b.getTokenType() != ELLIPSIS) {
                parseType(b);
            }
            if (b.getTokenType() == ELLIPSIS) {
                b.advanceLexer();
                parseType(b);
            }
            p.done(named ? PARAM : TYPE_REF);
            if (b.getTokenType() == COMMA) b.advanceLexer();
        }
        expect(b, RPAREN, "expected ')'");
        m.done(PARAM_LIST);
    }

    private void parseResults(PsiBuilder b) {
        // A result list continues the signature it belongs to, so it shares a line
        // with it. A `(` at the start of a new line opens the NEXT member's
        // parameter list: taking it as this member's results swallowed the next
        // method's name into a RESULT and its parameter into a TYPE_EXPR, which is
        // what put `Unmarshal` and `scan` under the wrong colours.
        if (b.getTokenType() == LPAREN) {
            PsiBuilder.Marker m = b.mark();
            b.advanceLexer();
            while (!b.eof() && b.getTokenType() != RPAREN) {
                PsiBuilder.Marker r = b.mark();
                while (nameThenType(b)) {
                    PsiBuilder.Marker n = b.mark();
                    b.advanceLexer();
                    n.done(NAME_DECL);
                }
                if (b.getTokenType() != RPAREN) {
                    parseType(b);
                }
                r.done(RESULT);
                if (b.getTokenType() == COMMA) b.advanceLexer();
            }
            expect(b, RPAREN, "expected ')'");
            m.done(RESULT_LIST);
        } else if (isTypeStart(b.getTokenType())) {
            PsiBuilder.Marker r = b.mark();
            PsiBuilder.Marker n = b.mark();
            if (nameThenType(b)) {
                b.advanceLexer();
                n.done(NAME_DECL);
            } else {
                n.drop();
            }
            parseType(b);
            r.done(RESULT);
        }
    }

    /**
     * True when a type can start at this token. The builtin names are the ones
     * the lexer gives their own token class - string, int32, bool, error - so a
     * test for IDENTIFIER alone saw every `(msg string)` as `msg` followed by
     * nothing, consumed the name as a type and left the type to be parsed as a
     * statement.
     */
    private boolean isTypeStart(IElementType t) {
        if (t == IDENTIFIER || t == LBRACK || t == MUL || t == CHAN || t == MAP
                || t == FUNC || t == STRUCT || t == INTERFACE || t == ARROW
                || t == LPAREN || t == TILDE || t == ELLIPSIS) {
            // ELLIPSIS included: a variadic parameter is `name ...T`, so the
            // three dots are what follows the name, and without this `parts`
            // in `func f(parts ...[]byte)` was taken for the type.
            return true;
        }
        if (t instanceof MoxieTokenType) {
            return ((MoxieTokenType) t).highlight() == MoxieTokenType.Highlight.BUILTIN;
        }
        return false;
    }

    /** True when an identifier here is a declared name with a type after it. */

    /** True when the next significant token after the cursor is the given one. */
    private boolean nextIs(PsiBuilder b, IElementType want) {
        for (int i = 1; i < 64; i++) {
            IElementType t = b.rawLookup(i);
            if (t == null) return false;
            if (t == com.intellij.psi.TokenType.WHITE_SPACE) continue;
            return t == want;
        }
        return false;
    }

    private boolean nameThenType(PsiBuilder b) {
        if (b.getTokenType() != IDENTIFIER) {
            return false;
        }
        IElementType next = lookAhead(b, 1);
        // A comma after the identifier is what makes a run of names a run:
        // `content, rem []byte` names both, and the type comes after the last.
        // Without this only the name directly before the type was a name, and the
        // rest of the run was parsed - and coloured - as types.
        return next == COMMA || isTypeStart(next);
    }

    /**
     * True when a newline lies between the cursor and the n-th significant token.
     *
     * <p>A field list needs it: `FileHeader` alone on a line is an embedded field,
     * a type, while `zip *Reader` on one line is a name and its type. The token
     * types are identical in both, and the only thing that separates them is the
     * line break.
     */
    /**
     * True when the current token is the first on its line, which is where a
     * one-line declaration ends. Looking forward cannot answer this: at `B` in
     * `A int32` / `B = 1` the newline is BEHIND the cursor.
     */
    private boolean lineBreakBefore(PsiBuilder b) {
        if (b.rawLookup(-1) != com.intellij.psi.TokenType.WHITE_SPACE) return false;
        int start = b.rawTokenTypeStart(-1);
        int end = b.rawTokenTypeStart(0);
        CharSequence text = b.getOriginalText();
        for (int k = start; k < end && k < text.length(); k++) {
            if (text.charAt(k) == '\n') return true;
        }
        return false;
    }

    private boolean newlineAhead(PsiBuilder b, int n) {
        CharSequence text = b.getOriginalText();
        int seen = 0;
        for (int i = 0; i < 256; i++) {
            IElementType t = b.rawLookup(i);
            if (t == null) return false;
            if (t == com.intellij.psi.TokenType.WHITE_SPACE) {
                int start = b.rawTokenTypeStart(i);
                int end = b.rawTokenTypeStart(i + 1);
                for (int k = start; k < end && k < text.length(); k++) {
                    if (text.charAt(k) == '\n') return true;
                }
                continue;
            }
            if (seen == n) return false;
            seen++;
        }
        return false;
    }

    /** As nameThenType, but only for a name and type on the same line. */
    private boolean nameThenTypeSameLine(PsiBuilder b) {
        return nameThenType(b) && !newlineAhead(b, 1);
    }

    /**
     * The n-th significant token from the cursor, whitespace skipped.
     *
     * <p>rawLookup() indexes raw tokens, and in a real PsiBuilder the whitespace
     * between two words is one of them - so rawLookup(1) is almost always
     * whitespace, not the next word. Every lookahead in this parser went through
     * it, which meant "is a type after this name" was always false and every
     * parameter, result and field name was parsed as a type. The harness that
     * "verified" the old code stripped whitespace, so it agreed with the bug.
     */
    private IElementType lookAhead(PsiBuilder b, int n) {
        int seen = 0;
        for (int i = 0; i < 256; i++) {
            IElementType t = b.rawLookup(i);
            if (t == null) return null;
            if (t == com.intellij.psi.TokenType.WHITE_SPACE) continue;
            if (seen == n) return t;
            seen++;
        }
        return null;
    }

    private void parseType(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        parseTypeInner(b);
        m.done(TYPE_EXPR);
    }

    private void parseTypeInner(PsiBuilder b) {
        IElementType t = b.getTokenType();
        if (t == null) return;
        if (t == IDENTIFIER) {
            b.advanceLexer();
            while (b.getTokenType() == DOT) {
                b.advanceLexer();
                if (b.getTokenType() == IDENTIFIER) b.advanceLexer();
            }
            // Generic instantiation.
            if (b.getTokenType() == LBRACK) {
                skipBalanced(b, LBRACK, RBRACK);
            }
            return;
        }
        if (t == MUL) {
            b.advanceLexer();
            parseType(b);
            return;
        }
        if (t == TILDE) {
            b.advanceLexer();
            parseType(b);
            return;
        }
        if (t == LBRACK) {
            b.advanceLexer();
            // []T, [n]T, [...]T, and Moxie's []T{:cap} / [n]T{:cap}.
            if (b.getTokenType() != RBRACK) {
                while (!b.eof() && b.getTokenType() != RBRACK) b.advanceLexer();
            }
            expect(b, RBRACK, "expected ']'");
            if (b.getTokenType() == COLON) {
                PsiBuilder.Marker s = b.mark();
                b.advanceLexer();
                skipUntilSpecEnd(b);
                s.done(SLICE_SIZE);
            }
            parseType(b);
            return;
        }
        if (t == CHAN) {
            b.advanceLexer();
            if (b.getTokenType() == ARROW) b.advanceLexer();
            parseType(b);
            if (b.getTokenType() == LBRACE) {
                PsiBuilder.Marker s = b.mark();
                skipBalanced(b, LBRACE, RBRACE);
                s.done(CHAN_SIZE);
            }
            return;
        }
        if (t == ARROW) {
            b.advanceLexer();
            if (b.getTokenType() == CHAN) b.advanceLexer();
            parseType(b);
            return;
        }
        if (t == MAP) {
            b.advanceLexer();
            if (b.getTokenType() == LBRACK) {
                b.advanceLexer();
                parseType(b);
                expect(b, RBRACK, "expected ']'");
            }
            parseType(b);
            return;
        }
        if (t == FUNC) {
            b.advanceLexer();
            if (b.getTokenType() == LPAREN) {
                // Real parameters, not a skipped group: `func(a ...Stringer)`
                // has a parameter name whose type is Stringer, and skipping the
                // group made every token in it a bare child of the TYPE_EXPR,
                // which is how a parameter name ended up coloured as a type.
                parseParams(b);
            }
            // A func type states its results in parentheses, so nothing else
            // may be read as one. Without this the next entry of a grouped
            // `type` block was a named result of the previous line:
            // `Err func(...)` followed by `LevelPrinter struct{...}` made
            // LevelPrinter a result, and it lost its type colour.
            if (b.getTokenType() == LPAREN) {
                parseResults(b);
            }
            return;
        }
        if (t == STRUCT) {
            b.advanceLexer();
            if (b.getTokenType() == LBRACE) parseFieldList(b);
            return;
        }
        if (t == INTERFACE) {
            b.advanceLexer();
            if (b.getTokenType() == LBRACE) parseFieldList(b);
            return;
        }
        if (t == LPAREN) {
            skipBalanced(b, LPAREN, RPAREN);
            return;
        }
        b.advanceLexer();
    }

    /** True when nothing follows the current token on its line. A `/` starts a
     * doc comment, which belongs to the next member, so it ends this line too. */
    private static boolean nameEndsTheLine(PsiBuilder b) {
        CharSequence text = b.getOriginalText();
        int off = b.getCurrentOffset() + (b.getTokenText() == null ? 0 : b.getTokenText().length());
        for (int i = off; i < text.length(); i++) {
            char c = text.charAt(i);
            if (c == '\n' || c == '/') return true;
            if (!Character.isWhitespace(c)) return false;
        }
        return true;
    }

    private void parseFieldList(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        expect(b, LBRACE, "expected '{'");
        while (!b.eof() && b.getTokenType() != RBRACE) {
            // A doc comment is a token, not whitespace, and the automatic
            // semicolon before it is a token too: a member whose line starts with
            // either matched none of the branches below and parsed as a type, which
            // is what put `Unmarshal(scan text.Scanner)` under a RESULT and its
            // parameter under a TYPE_EXPR.
            while (!b.eof()) {
                IElementType t0 = b.getTokenType();
                if (t0 == SEMI || MoxieTokens.COMMENTS.contains(t0)) {
                    b.advanceLexer();
                    continue;
                }
                break;
            }
            if (b.eof() || b.getTokenType() == RBRACE) {
                break;
            }
            PsiBuilder.Marker f = b.mark();
            // A field may carry several names and one type: `F, E, W, I, D, T
            // LevelPrinter`. Each name is a NAME_DECL; without this branch the
            // first one is read as an embedded type and every name in the run
            // draws as a type.
            if (b.getTokenType() == IDENTIFIER && !newlineAhead(b, 1) && lookAhead(b, 1) == COMMA) {
                while (b.getTokenType() == IDENTIFIER) {
                    PsiBuilder.Marker n = b.mark();
                    b.advanceLexer();
                    n.done(NAME_DECL);
                    if (b.getTokenType() == COMMA) {
                        b.advanceLexer();
                    } else {
                        break;
                    }
                }
                if (b.getTokenType() != RBRACE && b.getTokenType() != STRING_LITERAL) {
                    parseType(b);
                }
                if (b.getTokenType() == STRING_LITERAL) b.advanceLexer();
                f.done(FIELD);
                if (b.getTokenType() == SEMI) b.advanceLexer();
                continue;
            }
            // An interface method is a name, a parameter list and a result list:
            // `Unmarshal(b []byte) (err error)`. Decided before the heuristics,
            // because `nameThenType` reads the `(` after the name as the start of a
            // type and the whole signature then parses as one parenthesised type -
            // the name landed under a RESULT and its parameters under a TYPE_EXPR.
            // A lone name in a field list is an embedded type: `JSON` inside an
            // interface. A field always has a type after its name, so a name whose
            // line ends here is a type itself and must read gold.
            if (b.getTokenType() == IDENTIFIER && nameEndsTheLine(b)) {
                parseType(b);
                f.done(FIELD);
                if (b.getTokenType() == SEMI) b.advanceLexer();
                continue;
            }
            if (b.getTokenType() == IDENTIFIER && nextIs(b, LPAREN)) {
                PsiBuilder.Marker n = b.mark();
                b.advanceLexer();
                n.done(NAME_DECL);
                parseParams(b);
                // A result list shares the line with the parameter list it extends.
                // Reading it across a newline took the next member's `(` - which is
                // how `Unmarshal(scan text.Scanner)` ended up inside Marshal's FIELD,
                // its name in a RESULT and its parameter in a TYPE_EXPR.
                if (b.getTokenType() == LPAREN) {
                    parseResults(b);
                }
                f.done(FIELD);
                if (b.getTokenType() == SEMI) b.advanceLexer();
                continue;
            }
            while (nameThenTypeSameLine(b)) {
                PsiBuilder.Marker n = b.mark();
                b.advanceLexer();
                n.done(NAME_DECL);
                if (b.getTokenType() == COMMA) {
                    b.advanceLexer();
                } else {
                    break;
                }
            }
            if (b.getTokenType() == LPAREN) {
                // An interface method is a name followed by a signature:
                // `MarshWrite(w io.Writer) (err error)`. Parsed as a type the
                // whole parameter list became one parenthesised type, so the
                // parameter and result names inside it were inside a TYPE_EXPR
                // and drew as types.
                parseParams(b);
                parseResults(b);
            } else if (b.getTokenType() != RBRACE && b.getTokenType() != STRING_LITERAL) {
                parseType(b);
            }
            if (b.getTokenType() == STRING_LITERAL) b.advanceLexer(); // struct tag
            f.done(FIELD);
            if (b.getTokenType() == SEMI) b.advanceLexer();
        }
        expect(b, RBRACE, "expected '}'");
        m.done(FIELD_LIST);
    }

    private void parseBlock(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        expect(b, LBRACE, "expected '{'");
        while (!b.eof() && b.getTokenType() != RBRACE) {
            parseStatement(b);
        }
        expect(b, RBRACE, "expected '}'");
        m.done(BLOCK);
    }

    private void parseStatement(PsiBuilder b) {
        IElementType t = b.getTokenType();
        if (t == null) return;
        if (t == IF) { parseIf(b); return; }
        if (t == FOR) { parseFor(b); return; }
        if (t == SWITCH) { parseSwitch(b, SWITCH_STMT); return; }
        if (t == SELECT) { parseSwitch(b, SELECT_STMT); return; }
        if (t == RETURN) { parseReturn(b); return; }
        if (t == BREAK || t == CONTINUE || t == GOTO) { statementNode(b, BRANCH_STMT); return; }
        if (t == DEFER) { statementNode(b, GO_STMT); return; }
        if (t == VAR) { parseVarLike(b, VAR_DECL); return; }
        if (t == CONST) { parseVarLike(b, CONST_DECL); return; }
        if (t == TYPE) { parseTypeDecl(b); return; }
        if (t == FUNC) { parseFunc(b, false); return; }
        if (t == ENUM) { parseEnum(b); return; }
        if (t == LBRACE) { parseBlock(b); return; }
        expressionStatement(b);
    }

    private void statementNode(PsiBuilder b, IElementType kind) {
        PsiBuilder.Marker m = b.mark();
        b.advanceLexer();
        skipUntilStmtEnd(b);
        m.done(kind);
    }

    private void parseIf(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        b.advanceLexer();
        skipUntil(b, LBRACE);
        if (b.getTokenType() == LBRACE) parseBlock(b);
        if (b.getTokenType() == ELSE) {
            b.advanceLexer();
            if (b.getTokenType() == IF) {
                parseIf(b);
            } else if (b.getTokenType() == LBRACE) {
                parseBlock(b);
            }
        }
        m.done(IF_STMT);
    }

    private void parseFor(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        b.advanceLexer();
        skipUntil(b, LBRACE);
        if (b.getTokenType() == LBRACE) parseBlock(b);
        m.done(FOR_STMT);
    }

    private void parseSwitch(PsiBuilder b, IElementType kind) {
        PsiBuilder.Marker m = b.mark();
        b.advanceLexer();
        skipUntil(b, LBRACE);
        if (b.getTokenType() != LBRACE) {
            m.done(kind);
            return;
        }
        b.advanceLexer();
        while (!b.eof() && b.getTokenType() != RBRACE) {
            if (b.getTokenType() == CASE || b.getTokenType() == DEFAULT) {
                PsiBuilder.Marker c = b.mark();
                b.advanceLexer();
                skipUntil(b, COLON);
                if (b.getTokenType() == COLON) b.advanceLexer();
                while (!b.eof() && b.getTokenType() != CASE && b.getTokenType() != DEFAULT
                        && b.getTokenType() != RBRACE) {
                    parseStatement(b);
                }
                c.done(CASE_CLAUSE);
            } else {
                b.advanceLexer();
            }
        }
        expect(b, RBRACE, "expected '}'");
        m.done(kind);
    }

    private void expressionStatement(PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        boolean sawDefine = false;
        while (!b.eof()) {
            IElementType t = b.getTokenType();
            if (t == SEMI || t == RBRACE) break;
            if (t == DEFINE) sawDefine = true;
            // `&T{...}`: the T is a type, so it gets a TYPE_EXPR instead of being
            // one more expression token. Without it the type of an addressed
            // composite literal drew as plain text.
            if (t == AND && lookAhead(b, 1) == IDENTIFIER && lookAhead(b, 2) == LBRACE) {
                b.advanceLexer();
                parseType(b);
                parseCompositeLit(b);
                continue;
            }
            if (t == LBRACE || t == LPAREN || t == LBRACK) {
                skipBalanced(b, t, matching(t));
                continue;
            }
            if (isStatementStart(t)) break;
            b.advanceLexer();
        }
        if (b.getTokenType() == SEMI) b.advanceLexer();
        m.done(sawDefine ? SHORT_VAR_DECL : EXPR_STMT);
    }

    private IElementType matching(IElementType open) {
        if (open == LBRACE) return RBRACE;
        if (open == LPAREN) return RPAREN;
        return RBRACK;
    }

    /** Advances to the next token that starts a declaration, or to EOF. */
    private void skipToNextDeclaration(PsiBuilder b) {
        while (!b.eof() && !startsDeclaration(b.getTokenType())) {
            b.advanceLexer();
        }
    }

    /** True when a declaration begins here, so the previous one ended cleanly. */
    private boolean startsDeclaration(IElementType t) {
        return t == FUNC || t == TYPE || t == VAR || t == CONST || t == ENUM
                || t == IMPORT || t == PACKAGE;
    }

    private boolean isStatementStart(IElementType t) {
        return t == IF || t == FOR || t == SWITCH || t == SELECT || t == RETURN
                || t == BREAK || t == CONTINUE || t == GOTO || t == DEFER
                || t == VAR || t == CONST || t == TYPE || t == FUNC || t == ENUM;
    }

    private void skipBalanced(PsiBuilder b, IElementType open, IElementType close) {
        int depth = 0;
        while (!b.eof()) {
            IElementType t = b.getTokenType();
            if (t == open) depth++;
            if (t == close) {
                depth--;
                if (depth <= 0) {
                    b.advanceLexer();
                    return;
                }
            }
            b.advanceLexer();
        }
    }

    private void skipUntil(PsiBuilder b, IElementType target) {
        int depth = 0;
        while (!b.eof()) {
            IElementType t = b.getTokenType();
            if (depth == 0 && t == target) return;
            if (t == LPAREN || t == LBRACK || (t == LBRACE && target != LBRACE)) depth++;
            if (t == RPAREN || t == RBRACK || t == RBRACE) depth--;
            if (depth < 0) return;
            b.advanceLexer();
        }
    }

    private void skipUntilStmtEnd(PsiBuilder b) {
        int depth = 0;
        while (!b.eof()) {
            IElementType t = b.getTokenType();
            if (depth == 0 && (t == SEMI || t == RBRACE)) return;
            if (depth == 0 && isStatementStart(t)) return;
            if (t == LPAREN || t == LBRACK || t == LBRACE) depth++;
            if (t == RPAREN || t == RBRACK || t == RBRACE) depth--;
            if (depth < 0) return;
            b.advanceLexer();
        }
    }

    private void skipUntilSpecEnd(PsiBuilder b) {
        int depth = 0;
        while (!b.eof()) {
            IElementType t = b.getTokenType();
            if (depth == 0 && (t == SEMI || t == RPAREN)) return;
            if (t == LPAREN || t == LBRACK || t == LBRACE) depth++;
            if (t == RPAREN || t == RBRACK || t == RBRACE) {
                depth--;
                if (depth < 0) return;
            }
            b.advanceLexer();
        }
    }

    private void expect(PsiBuilder b, IElementType t, String message) {
        if (b.getTokenType() == t) {
            b.advanceLexer();
            return;
        }
        // At end of file the parser has simply run out of tokens, and what it says
        // ("expected '}'") describes the symptom of an earlier lexical error: an
        // unterminated string swallows the rest of the file, so the first missing
        // brace is reported at EOF and the real diagnostic - which `mxtogo check`
        // produces, with a line and column - is buried under it. The checker owns
        // the verdict; the parser stays quiet at EOF.
        if (!b.eof()) {
            b.error(message);
        }
    }
}
