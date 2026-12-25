package dev.moxie.ij;

import com.intellij.ide.structureView.StructureViewBuilder;
import com.intellij.ide.structureView.StructureViewModel;
import com.intellij.ide.structureView.StructureViewTreeElement;
import com.intellij.ide.structureView.TreeBasedStructureViewBuilder;
import com.intellij.ide.structureView.impl.common.PsiTreeElementBase;
import com.intellij.ide.util.treeView.smartTree.TreeElement;
import com.intellij.lang.ASTNode;
import com.intellij.navigation.ItemPresentation;
import com.intellij.openapi.editor.Editor;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import com.intellij.util.ArrayUtil;
import dev.moxie.ij.psi.MoxieElementTypes;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import javax.swing.Icon;

/**
 * Structure view over declarations: functions (with receiver), types, vars,
 * consts and enums. Names come from the NAME_DECL nodes the parser emits.
 */
public final class MoxieStructureViewFactory implements com.intellij.lang.PsiStructureViewFactory {
    @Override
    public @Nullable StructureViewBuilder getStructureViewBuilder(@NotNull PsiFile psiFile) {
        if (!(psiFile instanceof MoxieParserDefinition.MoxieFile)) return null;
        return new TreeBasedStructureViewBuilder() {
            @Override
            public @NotNull StructureViewModel createStructureViewModel(@Nullable Editor editor) {
                return new com.intellij.ide.structureView.StructureViewModelBase(
                        psiFile, editor, new FileElement(psiFile));
            }
        };
    }

    private static final class FileElement extends PsiTreeElementBase<PsiElement>
            implements StructureViewTreeElement {
        FileElement(PsiElement element) {
            super(element);
        }

        @Override
        public @NotNull java.util.Collection<StructureViewTreeElement> getChildrenBase() {
            PsiElement file = getElement();
            java.util.List<StructureViewTreeElement> out = new java.util.ArrayList<>();
            if (file == null) return out;
            PsiElement child = file.getFirstChild();
            while (child != null) {
                ASTNode n = child.getNode();
                if (n != null && isDeclaration(n.getElementType())) {
                    out.add(new DeclElement(child));
                }
                child = child.getNextSibling();
            }
            return out;
        }

        private static boolean isDeclaration(com.intellij.psi.tree.IElementType t) {
            return t == MoxieElementTypes.FUNC_DECL
                    || t == MoxieElementTypes.TYPE_DECL
                    || t == MoxieElementTypes.VAR_DECL
                    || t == MoxieElementTypes.CONST_DECL
                    || t == MoxieElementTypes.ENUM_DECL;
        }

        @Override
        public @Nullable String getPresentableText() {
            return "file";
        }
    }

    private static final class DeclElement extends PsiTreeElementBase<PsiElement>
            implements StructureViewTreeElement {
        DeclElement(PsiElement element) {
            super(element);
        }

        @Override
        public @NotNull java.util.Collection<StructureViewTreeElement> getChildrenBase() {
            return java.util.List.of();
        }

        @Override
        public @Nullable String getPresentableText() {
            String name = firstName(getElement());
            return name == null ? kindOf(getElement()) : name;
        }

        @Override
        public @Nullable String getLocationString() {
            PsiElement e = getElement();
            String text = e == null ? "" : e.getText();
            String detail = text == null ? "" : text.replaceAll("\\s+", " ");
            return detail.length() > 60 ? detail.substring(0, 57) + "..." : detail;
        }

        @Override
        public @NotNull ItemPresentation getPresentation() {
            PsiElement e = getElement();
            String text = e == null ? "" : e.getText();
            String name = firstName(e);
            String kind = kindOf(e);
            String detail = text == null ? "" : text.replaceAll("\\s+", " ");
            if (detail.length() > 60) detail = detail.substring(0, 57) + "...";
            return new SimplePresentation(name == null ? kind : name, detail);
        }

        private static String kindOf(PsiElement e) {
            if (e == null || e.getNode() == null) return "decl";
            com.intellij.psi.tree.IElementType t = e.getNode().getElementType();
            if (t == MoxieElementTypes.FUNC_DECL) return "func";
            if (t == MoxieElementTypes.TYPE_DECL) return "type";
            if (t == MoxieElementTypes.VAR_DECL) return "var";
            if (t == MoxieElementTypes.CONST_DECL) return "const";
            if (t == MoxieElementTypes.ENUM_DECL) return "enum";
            return "decl";
        }

        private static String firstName(PsiElement e) {
            if (e == null) return null;
            PsiElement child = e.getFirstChild();
            while (child != null) {
                ASTNode n = child.getNode();
                if (n != null && n.getElementType() == MoxieElementTypes.NAME_DECL) {
                    return n.getText();
                }
                child = child.getNextSibling();
            }
            // The name may sit one level down (FUNC_DECL -> NAME_DECL is direct,
            // TYPE_DECL -> TYPE_SPEC -> NAME_DECL is not).
            child = e.getFirstChild();
            while (child != null) {
                String nested = firstName(child);
                if (nested != null) return nested;
                child = child.getNextSibling();
            }
            return null;
        }

        @Override
        public boolean canNavigate() {
            return true;
        }

        @Override
        public boolean canNavigateToSource() {
            return true;
        }
    }

    private static final class SimplePresentation implements ItemPresentation {
        private final String name;
        private final String location;

        SimplePresentation(String name, String location) {
            this.name = name;
            this.location = location;
        }

        @Override
        public @Nullable String getPresentableText() {
            return name;
        }

        @Override
        public @Nullable String getLocationString() {
            return location;
        }

        @Override
        public @Nullable Icon getIcon(boolean unused) {
            return null;
        }
    }
}
