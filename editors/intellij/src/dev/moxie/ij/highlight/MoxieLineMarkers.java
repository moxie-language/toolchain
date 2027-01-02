package dev.moxie.ij.highlight;

import com.intellij.codeInsight.daemon.LineMarkerInfo;
import com.intellij.codeInsight.daemon.RelatedItemLineMarkerInfo;
import com.intellij.codeInsight.daemon.RelatedItemLineMarkerProvider;
import com.intellij.codeInsight.daemon.LineMarkerProvider;
import com.intellij.codeInsight.navigation.NavigationGutterIconBuilder;
import com.intellij.icons.AllIcons;
import com.intellij.navigation.GotoRelatedItem;
import com.intellij.openapi.vfs.LocalFileSystem;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import com.intellij.psi.PsiManager;
import com.intellij.psi.tree.IElementType;
import dev.moxie.ij.index.MoxieDecl;
import dev.moxie.ij.index.MoxieSourceIndex;
import dev.moxie.ij.lexer.MoxieTokens;
import dev.moxie.ij.psi.MoxieElementTypes;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import java.util.ArrayList;
import java.util.List;
import java.util.Set;

/**
 * The gutter marks that say which interfaces a type implements, and where an
 * interface is implemented.
 *
 * <p>GoLand draws these for Go - a struct carries a mark listing the interfaces
 * it implements, an interface carries one listing the types that implement it, a
 * method carries one pointing at the interface method it satisfies - and the
 * editor showed nothing for Moxie, so the relation had to be found by eye.
 *
 * <p>The method sets come from {@link MoxieSourceIndex}, which reads every file's
 * token stream once, so the relation is project-wide: `event.E` implements
 * `codec.JSON` even though `event` never imports `codec`. Deciding it from PSI
 * at marker time would mean walking every file in the project on every daemon
 * pass, which is why the index owns this.
 *
 * <p>Satisfiability is by METHOD NAME. A real check needs parameters and results
 * as well as names, and a mark that is occasionally generous costs less than one
 * that is usually absent.
 */
public final class MoxieLineMarkers extends RelatedItemLineMarkerProvider {

    /**
     * The related-item hook, not `getLineMarkerInfo`.
     *
     * <p>A marker that carries its own items has to come through this method: the daemon
     * collects plain line markers and related-item markers by different routes, and a
     * RelatedItemLineMarkerInfo returned from getLineMarkerInfo is accepted and then never
     * drawn - the icons vanished with no exception at all.
     */
    @Override
    protected void collectNavigationMarkers(@NotNull PsiElement element,
            @NotNull java.util.Collection<? super RelatedItemLineMarkerInfo<?>> result) {
        RelatedItemLineMarkerInfo<?> info = markerFor(element);
        if (info != null) {
            result.add(info);
        }
    }

    private @Nullable RelatedItemLineMarkerInfo<?> markerFor(@NotNull PsiElement element) {
        if (element.getNode() == null
                || element.getNode().getElementType() != MoxieTokens.IDENTIFIER) {
            return null;
        }
        PsiFile file = element.getContainingFile();
        PsiElement owner = enclosingDecl(element);
        if (file == null || owner == null || owner.getNode() == null) {
            return null;
        }
        String name = element.getText();
        if (name.isEmpty()) {
            return null;
        }
        MoxieSourceIndex index = MoxieSourceIndex.getInstance(file.getProject());
        String dir = file.getVirtualFile() == null ? null : index.dirOf(file.getVirtualFile());
        if (dir == null) {
            return null;
        }
        IElementType type = owner.getNode().getElementType();

        if (type == MoxieElementTypes.TYPE_DECL) {
            String kind = bodyKind(owner);
            if ("struct".equals(kind)) {
                return marker(element, resolveAll(file, index.interfacesOf(dir, name)),
                        AllIcons.Gutter.ImplementedMethod, "implements");
            }
            if ("interface".equals(kind)) {
                return marker(element, resolveAll(file, index.implementorsOf(dir, name)),
                        AllIcons.Gutter.ImplementedMethod, "implemented by");
            }
            return null;
        }

        if (type == MoxieElementTypes.FUNC_DECL && receiverOf(owner) != null) {
            String recvType = receiverTypeName(receiverOf(owner));
            if (recvType == null) {
                return null;
            }
            return marker(element, resolveAll(file,
                            index.methodDeclsSatisfiedBy(dir, recvType, name)),
                    AllIcons.Gutter.ImplementingMethod, "satisfies the interface method");
        }
        return null;
    }

    private static List<PsiElement> resolveAll(PsiFile context, List<MoxieDecl> decls) {
        List<PsiElement> out = new ArrayList<>();
        for (MoxieDecl decl : decls) {
            add(out, resolve(context, decl));
        }
        return out;
    }

    private static @Nullable RelatedItemLineMarkerInfo<?> marker(@NotNull PsiElement element,
                                                                 @NotNull List<PsiElement> targets,
                                                                 @NotNull javax.swing.Icon icon,
                                                                 @NotNull String tooltip) {
        if (targets.isEmpty()) {
            return null;
        }
        List<String> labels = new ArrayList<>();
        for (PsiElement target : targets) {
            PsiFile targetFile = target.getContainingFile();
            String path = targetFile == null || targetFile.getVirtualFile() == null
                    ? "" : targetFile.getVirtualFile().getPath();
            labels.add(target.getText() + (path.isEmpty() ? "" : " (" + containerOf(element, target) + ")"));
        }
        return relatedMarker(element, targets, icon, tooltip);
    }

    /**
     * A gutter mark built as the platform's related-item marker.
     *
     * <p>Not a hand-written GutterIconRenderer: the platform casts the renderer to
     * LineMarkerInfo.LineMarkerGutterIconRenderer and throws a ClassCastException for
     * anything else, which killed the click and the menu while the icon still drew. The
     * marker type decides the renderer type, and this one carries its own items, whose
     * names and containers are what the popup lists.
     */
    private static @Nullable RelatedItemLineMarkerInfo<?> relatedMarker(@NotNull PsiElement element,
                                                            @NotNull List<PsiElement> targets,
                                                            @NotNull javax.swing.Icon icon,
                                                            @NotNull String tooltip) {
        if (targets.isEmpty()) {
            return null;
        }
        List<GotoRelatedItem> items = new ArrayList<>();
        List<String> labels = new ArrayList<>();
        for (PsiElement target : targets) {
            String container = containerOf(element, target);
            items.add(new MoxieRelatedItem(target, target.getText(), container));
            labels.add(target.getText() + (container.isEmpty() ? "" : " (in " + container + ")"));
        }
        String title = tooltip + " " + items.size();
        com.intellij.codeInsight.daemon.GutterIconNavigationHandler<PsiElement> handler =
                (java.awt.event.MouseEvent e, PsiElement el) -> choose(e, targets, labels, title);
        return new com.intellij.codeInsight.daemon.RelatedItemLineMarkerInfo<PsiElement>(
                element, element.getTextRange(), icon,
                com.intellij.codeHighlighting.Pass.UPDATE_ALL, e -> title, handler,
                com.intellij.openapi.editor.markup.GutterIconRenderer.Alignment.LEFT, items);
    }

    private static void choose(java.awt.event.MouseEvent e, List<PsiElement> targets,
                               List<String> labels, String title) {
        if (targets.size() == 1) {
            com.intellij.codeInsight.navigation.NavigationUtil
                    .openFileWithPsiElement(targets.get(0), true, true);
            return;
        }
        com.intellij.openapi.ui.popup.IPopupChooserBuilder<String> builder =
                com.intellij.openapi.ui.popup.JBPopupFactory.getInstance()
                        .createPopupChooserBuilder(labels);
        builder.setTitle(title);
        builder.setItemChosenCallback((String label) -> {
            int at = labels.indexOf(label);
            if (at >= 0) {
                com.intellij.codeInsight.navigation.NavigationUtil
                        .openFileWithPsiElement(targets.get(at), true, true);
            }
        });
        com.intellij.openapi.ui.popup.JBPopup popup = builder.createPopup();
        if (e != null && e.getComponent() != null) {
            // At the pointer, not underneath the editor component: the click arrives from the
            // gutter, and showUnderneathOf placed the list at the bottom of the editor, far
            // from the icon that was clicked.
            popup.show(new com.intellij.ui.awt.RelativePoint(e.getComponent(), e.getPoint()));
        }
    }

    /** A path relative to the project root, which is the shape of an import path here. */
    private static String shortPath(PsiElement context, String path) {
        String base = context.getProject() == null ? null : context.getProject().getBasePath();
        if (base != null && path.startsWith(base)) {
            String rel = path.substring(base.length());
            while (rel.startsWith("/")) {
                rel = rel.substring(1);
            }
            int slash = rel.lastIndexOf('/');
            return slash > 0 ? rel.substring(0, slash) : rel;
        }
        int slash = path.lastIndexOf('/');
        if (slash < 0) {
            return path;
        }
        int prev = path.lastIndexOf('/', slash - 1);
        return prev < 0 ? path.substring(0, slash) : path.substring(prev + 1, slash);
    }

    /**
     * Where a target lives, as the popup's "(in ...)" line: its package directory relative
     * to the project root, which is the shape of an import path here.
     */
    private static String containerOf(PsiElement context, PsiElement target) {
        PsiFile file = target.getContainingFile();
        if (file == null || file.getVirtualFile() == null) {
            return "";
        }
        String path = file.getVirtualFile().getPath();
        String base = context.getProject() == null ? null : context.getProject().getBasePath();
        if (base != null && path.startsWith(base)) {
            String rel = path.substring(base.length());
            while (rel.startsWith("/")) {
                rel = rel.substring(1);
            }
            int slash = rel.lastIndexOf('/');
            return slash > 0 ? rel.substring(0, slash) : rel;
        }
        // Not under this project: the toolchain, or a checkout named on MOXIEPATH.
        int slash = path.lastIndexOf('/');
        if (slash < 0) {
            return path;
        }
        int prev = path.lastIndexOf('/', slash - 1);
        return prev < 0 ? path.substring(0, slash) : path.substring(prev + 1, slash);
    }

    private static void add(List<PsiElement> into, @Nullable PsiElement element) {
        if (element != null && !into.contains(element)) {
            into.add(element);
        }
    }

    /** The element at a declaration's offset, or null when the file or offset is gone. */
    private static @Nullable PsiElement resolve(PsiFile context, @Nullable MoxieDecl decl) {
        if (decl == null) {
            return null;
        }
        VirtualFile vf = LocalFileSystem.getInstance().findFileByPath(decl.path);
        if (vf == null) {
            return null;
        }
        PsiFile target = PsiManager.getInstance(context.getProject()).findFile(vf);
        if (target == null) {
            return null;
        }
        return target.findElementAt(Math.min(decl.offset, Math.max(0, target.getTextLength() - 1)));
    }

    /** The declaration a name belongs to: the first TYPE_DECL, FUNC_DECL or FIELD above it. */
    private static @Nullable PsiElement enclosingDecl(PsiElement leaf) {
        PsiElement up = leaf.getParent();
        for (int depth = 0; depth < 5 && up != null && up.getNode() != null; depth++) {
            IElementType t = up.getNode().getElementType();
            if (t == MoxieElementTypes.TYPE_DECL || t == MoxieElementTypes.FUNC_DECL) {
                return up;
            }
            up = up.getParent();
        }
        return null;
    }

    /** The receiver's type name, without the pointer star. */
    private static @Nullable String receiverTypeName(PsiElement recv) {
        String text = recv.getText();
        int at = text.indexOf(')');
        String head = at >= 0 ? text.substring(0, at) : text;
        int last = -1;
        for (int i = 0; i < head.length(); i++) {
            char c = head.charAt(i);
            if (Character.isLetterOrDigit(c) || c == '_') {
                last = i;
            }
        }
        if (last < 0) {
            return null;
        }
        int start = last;
        while (start > 0 && (Character.isLetterOrDigit(head.charAt(start - 1))
                || head.charAt(start - 1) == '_')) {
            start--;
        }
        return head.substring(start, last + 1);
    }

    /** "interface", "struct" or null, from the keyword that opens the type body. */
    private static @Nullable String bodyKind(PsiElement typeDecl) {
        for (PsiElement child = typeDecl.getFirstChild(); child != null; child = child.getNextSibling()) {
            if (child.getNode() == null) {
                continue;
            }
            IElementType t = child.getNode().getElementType();
            if (t == MoxieElementTypes.INTERFACE_TYPE || t == MoxieTokens.INTERFACE) {
                return "interface";
            }
            if (t == MoxieElementTypes.STRUCT_TYPE || t == MoxieTokens.STRUCT) {
                return "struct";
            }
        }
        String text = typeDecl.getText();
        int brace = text.indexOf('{');
        String head = brace > 0 ? text.substring(0, brace) : text;
        if (head.contains("struct")) {
            return "struct";
        }
        if (head.contains("interface")) {
            return "interface";
        }
        return null;
    }

    private static @Nullable PsiElement receiverOf(PsiElement funcDecl) {
        for (PsiElement child = funcDecl.getFirstChild(); child != null; child = child.getNextSibling()) {
            if (child.getNode() != null
                    && child.getNode().getElementType() == MoxieElementTypes.RECEIVER) {
                return child;
            }
        }
        return null;
    }
}
