package dev.moxie.ij.psi;

import com.intellij.openapi.editor.Document;
import com.intellij.openapi.util.TextRange;
import com.intellij.openapi.vfs.LocalFileSystem;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.psi.PsiDocumentManager;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import com.intellij.psi.PsiManager;
import com.intellij.psi.PsiReferenceBase;
import dev.moxie.ij.index.MoxieDecl;
import dev.moxie.ij.index.MoxieResolver;
import dev.moxie.ij.index.MoxieSourceIndex;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

/**
 * A use of a name, pointing at its declaration.
 *
 * <p>Resolution is the same resolver go-to-declaration uses: the package's own names for
 * package-scope declarations, and a member of a value for a selector. The answer is a path and an
 * offset, which is where the declaration's name sits; the PSI element at that offset is what a
 * reference must return, because the platform compares the two to decide which references a
 * rename has to rewrite.
 */
public final class MoxieReference extends PsiReferenceBase<PsiElement> {

    public MoxieReference(@NotNull PsiElement element) {
        // The whole element is the name: an identifier leaf has no surrounding syntax to trim.
        super(element, new TextRange(0, element.getTextLength()));
    }

    @Override
    public @Nullable PsiElement resolve() {
        PsiFile file = getElement().getContainingFile();
        if (file == null) {
            return null;
        }
        MoxieSourceIndex index = MoxieSourceIndex.getInstance(file.getProject());
        if (index == null) {
            return null;
        }
        MoxieDecl decl = new MoxieResolver(index).resolve(getElement());
        if (decl == null) {
            // A local, a parameter, a field: the name index has no entry for it, and the compiler
            // does. Its map is built after a save, so an early resolve answers null and the next
            // pass answers properly.
            PsiElement fromMap = resolveThroughCompiler(getElement());
            if (fromMap != null) {
                return fromMap;
            }
            return null;
        }
        VirtualFile vf = LocalFileSystem.getInstance().findFileByPath(decl.path);
        if (vf == null) {
            return null;
        }
        PsiFile target = PsiManager.getInstance(file.getProject()).findFile(vf);
        if (target == null) {
            return null;
        }
        PsiElement at = target.findElementAt(decl.offset);
        if (at == null) {
            return null;
        }
        // The index stores the offset of the name itself; a composite at that offset would not
        // compare equal to the leaf the caret lands on, and rename would rewrite nothing.
        while (at instanceof MoxieIdent == false && at.getFirstChild() != null
                && at.getTextRange().getStartOffset() == decl.offset) {
            at = at.getFirstChild();
        }
        return at;
    }

    @Override
    public PsiElement handleElementRename(@NotNull String newName) {
        PsiElement element = getElement();
        PsiFile file = element.getContainingFile();
        Document doc = PsiDocumentManager.getInstance(element.getProject()).getDocument(file);
        if (doc != null) {
            TextRange range = element.getTextRange();
            doc.replaceString(range.getStartOffset(), range.getEndOffset(), newName);
            PsiDocumentManager.getInstance(element.getProject()).commitDocument(doc);
        }
        return element;
    }

    @Override
    public Object @NotNull [] getVariants() {
        // No completion here: the index does not record every local, and a wrong list is worse
        // than none.
        return new Object[0];
    }

    /**
     * The declaration the compiler names for this use, or null while its map is being built.
     *
     * <p>This is what makes a local renameable: `mxtogo symbols` reports every identifier and the
     * declaration it refers to, including the ones that are not package scope.
     */
    private static @Nullable PsiElement resolveThroughCompiler(@NotNull PsiElement element) {
        PsiFile file = element.getContainingFile();
        if (file == null) {
            return null;
        }
        dev.moxie.ij.tool.MoxieSymbols.Sym sym = dev.moxie.ij.tool.MoxieSymbols.at(
                file, element.getTextRange().getStartOffset(), element.getText());
        if (sym == null) {
            return null;
        }
        VirtualFile vf = LocalFileSystem.getInstance().findFileByPath(sym.declPath());
        if (vf == null) {
            return null;
        }
        PsiFile target = PsiManager.getInstance(file.getProject()).findFile(vf);
        if (target == null) {
            return null;
        }
        Document doc = PsiDocumentManager.getInstance(target.getProject()).getDocument(target);
        if (doc == null || sym.declLine() < 1 || sym.declLine() > doc.getLineCount()) {
            return null;
        }
        int start = doc.getLineStartOffset(sym.declLine() - 1);
        int end = doc.getLineEndOffset(sym.declLine() - 1);
        String line = doc.getText(new TextRange(start, end));
        String name = sym.name();
        for (int i = line.indexOf(name); i >= 0; i = line.indexOf(name, i + 1)) {
            int after = i + name.length();
            boolean leftOk = i == 0 || !isIdent(line.charAt(i - 1));
            boolean rightOk = after >= line.length() || !isIdent(line.charAt(after));
            if (leftOk && rightOk) {
                PsiElement at = target.findElementAt(start + i);
                if (at != null) {
                    return at;
                }
            }
        }
        return null;
    }

    private static boolean isIdent(char c) {
        return Character.isLetterOrDigit(c) || c == '_';
    }
}
