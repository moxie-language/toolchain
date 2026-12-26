package dev.moxie.ij.index;

import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import com.intellij.psi.util.PsiTreeUtil;
import dev.moxie.ij.psi.MoxieElementTypes;
import org.jetbrains.annotations.Nullable;

import java.util.ArrayList;
import java.util.List;

/**
 * Resolves a name to the declaration it means.
 *
 * <p>Three steps, in the order the language resolves them: a selector's member
 * through the file's own import of that qualifier, then the file's package, and
 * nothing else. What it deliberately does not do is guess: an unresolved name
 * answers null and the caller keeps whatever syntactic rule it had.
 */
public final class MoxieResolver {
    private final MoxieSourceIndex index;

    public MoxieResolver(MoxieSourceIndex index) {
        this.index = index;
    }

    /** The declaration an identifier names, or null. */
    public @Nullable MoxieDecl resolve(PsiElement element) {
        if (element == null || element.getNode() == null || index == null) {
            return null;
        }
        PsiFile file = element.getContainingFile();
        if (file == null || file.getVirtualFile() == null) {
            return null;
        }
        String name = element.getText();
        if (name.isEmpty()) {
            return null;
        }
        PsiElement prev = prevSignificant(element);
        if (prev != null && ".".equals(prev.getText())) {
            PsiElement qualifier = prevSignificant(prev);
            if (qualifier == null) {
                return null;
            }
            String importPath = importPathFor(file, qualifier.getText());
            String dir = importPath == null ? null : index.resolveImportPath(importPath);
            if (dir == null) {
                // A bare qualifier: this tree writes `fmt.Sprint` and
                // `codec.Envelope` without importing them.
                dir = index.dirForQualifier(qualifier.getText());
            }
            if (dir == null) {
                // Then it is a field or method of a value, which needs the value's
                // type - a type checker's job, not an index of names.
                return null;
            }
            return index.find(dir, name);
        }
        return index.find(index.dirOf(file.getVirtualFile()), name);
    }

    /**
     * Where the name resolves to as a file and offset, for navigation. The offset is
     * the declaration's own token, so the caret lands on the name.
     */
    public @Nullable MoxieDecl declarationOf(PsiElement element) {
        return resolve(element);
    }

    /** The import path a qualifier names in this file, or null. */
    static @Nullable String importPathFor(PsiFile file, String qualifier) {
        for (String[] spec : imports(file)) {
            if (spec[0].equals(qualifier)) {
                return spec[1];
            }
        }
        return null;
    }

    /** Every import of a file as {local name, path}. */
    public static List<String[]> imports(PsiFile file) {
        List<String[]> out = new ArrayList<>();
        for (PsiElement spec : PsiTreeUtil.findChildrenOfType(file, PsiElement.class)) {
            if (spec.getNode() == null
                    || spec.getNode().getElementType() != MoxieElementTypes.IMPORT_SPEC) {
                continue;
            }
            String text = spec.getText().trim();
            int quote = text.indexOf('"');
            if (quote < 0) {
                continue;
            }
            int close = text.lastIndexOf('"');
            if (close <= quote) {
                continue;
            }
            String path = text.substring(quote + 1, close);
            String alias = text.substring(0, quote).trim();
            String local;
            if (!alias.isEmpty()) {
                local = alias;
            } else {
                int slash = path.lastIndexOf('/');
                local = slash < 0 ? path : path.substring(slash + 1);
            }
            if (!local.isEmpty()) {
                out.add(new String[]{local, path});
            }
        }
        return out;
    }

    static @Nullable PsiElement prevSignificant(PsiElement element) {
        PsiElement e = element.getPrevSibling();
        while (e != null && isTrivial(e)) {
            e = e.getPrevSibling();
        }
        return e;
    }

    private static boolean isTrivial(PsiElement e) {
        if (e.getNode() == null) {
            return false;
        }
        if (e.getNode().getElementType() == com.intellij.psi.TokenType.WHITE_SPACE) {
            return true;
        }
        String t = e.getText();
        return t.isBlank()
                || e.getNode().getElementType() == dev.moxie.ij.lexer.MoxieTokens.LINE_COMMENT
                || e.getNode().getElementType() == dev.moxie.ij.lexer.MoxieTokens.BLOCK_COMMENT;
    }
}
