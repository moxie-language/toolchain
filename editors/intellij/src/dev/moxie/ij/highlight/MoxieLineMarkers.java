package dev.moxie.ij.highlight;

import com.intellij.codeInsight.daemon.LineMarkerInfo;
import com.intellij.codeInsight.daemon.LineMarkerProvider;
import com.intellij.codeInsight.navigation.NavigationGutterIconBuilder;
import com.intellij.icons.AllIcons;
import com.intellij.openapi.diagnostic.Logger;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import com.intellij.psi.PsiManager;
import com.intellij.psi.tree.IElementType;
import com.intellij.psi.util.PsiTreeUtil;
import dev.moxie.ij.lexer.MoxieTokens;
import dev.moxie.ij.psi.MoxieElementTypes;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Set;

/**
 * The gutter marks that say which interfaces a type implements, and where an
 * interface method is implemented.
 *
 * <p>GoLand draws these for Go - a struct carries a mark listing the interfaces
 * it implements, and each method carries one pointing at the interface method it
 * satisfies - and the editor showed nothing for Moxie, so the relation had to be
 * found by eye.
 *
 * <p>Satisfiability is decided by METHOD NAME within the package. That is
 * deliberate: a real check needs each method's signature as well as its name, and
 * a mark that is occasionally generous costs less than one that is usually
 * absent. Embedded interfaces are followed, so `codec.Envelope` contributes its
 * methods to the type that embeds it.
 */
public final class MoxieLineMarkers implements LineMarkerProvider {

    /**
     * Temporary diagnostic. The gutter marks did not appear and there was no way to tell a
     * provider that never ran from one that ran and found nothing; this names both. Remove once
     * the marks are confirmed.
     */
    private static final Logger LOG = Logger.getInstance(MoxieLineMarkers.class);
    private static final java.util.concurrent.atomic.AtomicInteger SEEN =
            new java.util.concurrent.atomic.AtomicInteger();
    private static final java.util.concurrent.atomic.AtomicInteger CALLS =
            new java.util.concurrent.atomic.AtomicInteger();

    @Override
    public @Nullable LineMarkerInfo<?> getLineMarkerInfo(@NotNull PsiElement element) {
        // ERROR, not INFO: the earlier INFO probes said nothing and there was no way to tell
        // "the provider was never asked" from "asked and matched nothing". Three lines per
        // session at ERROR level cannot be missed.
        int call = CALLS.incrementAndGet();
        if (call <= 8) {
            StringBuilder chain = new StringBuilder();
            PsiElement up = element;
            for (int d = 0; d < 5 && up != null; d++) {
                String text = up.getText();
                chain.append(" <").append(up.getNode() == null ? "?" : up.getNode().getElementType())
                        .append(':').append(text.length() > 18 ? text.substring(0, 18) + ".." : text)
                        .append('>');
                up = up.getParent();
            }
            LOG.error("MOXIEMARKCHAIN " + chain);
        }
        if (call <= 3 || call % 2000 == 0) {
            LOG.error("MOXIEMARKPING call=" + call + " leaf="
                    + (element.getNode() == null ? "null" : element.getNode().getElementType())
                    + " file=" + element.getContainingFile().getName());
        }

        if (element.getNode() == null
                || element.getNode().getElementType() != MoxieTokens.IDENTIFIER) {
            return null;
        }
        PsiFile file = element.getContainingFile();
        PsiElement owner = element.getParent();
        if (file == null || owner == null || owner.getNode() == null) {
            return null;
        }
        // The identifier's parent is a wrapper, not the declaration. The log showed
        // `leaf=identifier parent=NAME_DECL` and the declaration one level above that, and the
        // parser wraps in more than one way, so walk out to the first declaration-shaped
        // ancestor rather than assuming exactly one NAME_DECL. Guessing the wrapper is what
        // made every branch below unreachable.
        owner = enclosingDecl(element);
        String name = element.getText();
        if (name.isEmpty()) {
            return null;
        }
        IElementType type = owner.getNode().getElementType();
        List<PsiFile> pkg = packageFiles(file);
        if (SEEN.incrementAndGet() <= 40) {
            LOG.info("MOXIEMARK visit " + type + " [" + name + "] in "
                    + file.getName() + " kind=" + bodyKind(owner)
                    + " recv=" + (receiverOf(owner) != null));
        }

        if (type == MoxieElementTypes.TYPE_DECL && "struct".equals(bodyKind(owner))) {
            // A struct: the interfaces whose methods it all has.
            Set<String> have = structMethods(pkg, name);
            List<PsiElement> targets = new ArrayList<>();
            int count = 0;
            for (PsiFile f : pkg) {
                for (PsiElement decl : descendants(f, MoxieElementTypes.TYPE_DECL)) {
                    if (!"interface".equals(bodyKind(decl))) {
                        continue;
                    }
                    String iface = nameOf(decl);
                    if (iface == null || iface.isEmpty()) {
                        continue;
                    }
                    Set<String> want = new LinkedHashSet<>();
                    interfaceMethods(f, decl, want, new LinkedHashSet<>());
                    if (want.isEmpty() || !have.containsAll(want)) {
                        continue;
                    }
                    PsiElement token = nameToken(decl);
                    if (token != null) {
                        targets.add(token);
                        count++;
                    }
                }
            }
            if (targets.isEmpty()) {
                return null;
            }
            LOG.info("MOXIEMARK struct " + name + " implements " + count);
            return NavigationGutterIconBuilder.create(AllIcons.Gutter.ImplementedMethod)
                    .setTargets(targets)
                    .setTooltipText("implements " + count + (count == 1 ? " interface" : " interfaces"))
                    .createLineMarkerInfo(element);
        }

        if (type == MoxieElementTypes.FUNC_DECL && receiverOf(owner) != null) {
            // A method: the interface methods it satisfies.
            List<PsiElement> targets = new ArrayList<>();
            for (PsiFile f : pkg) {
                for (PsiElement decl : descendants(f, MoxieElementTypes.TYPE_DECL)) {
                    if (!"interface".equals(bodyKind(decl))) {
                        continue;
                    }
                    Set<String> want = new LinkedHashSet<>();
                    interfaceMethods(f, decl, want, new LinkedHashSet<>());
                    if (!want.contains(name)) {
                        continue;
                    }
                    for (PsiElement field : descendants(decl, MoxieElementTypes.FIELD)) {
                        if (name.equals(nameOf(field))) {
                            PsiElement token = nameToken(field);
                            if (token != null) {
                                targets.add(token);
                            }
                        }
                    }
                }
            }
            if (targets.isEmpty()) {
                return null;
            }
            LOG.info("MOXIEMARK method " + name + " targets " + targets.size());
            return NavigationGutterIconBuilder.create(AllIcons.Gutter.ImplementingMethod)
                    .setTargets(targets)
                    .setTooltipText("satisfies the interface method")
                    .createLineMarkerInfo(element);
        }

        if (type == MoxieElementTypes.FIELD && insideInterface(owner)) {
            // An interface method: the methods that implement it.
            List<PsiElement> targets = new ArrayList<>();
            for (PsiFile f : pkg) {
                for (PsiElement decl : descendants(f, MoxieElementTypes.FUNC_DECL)) {
                    if (receiverOf(decl) == null || !name.equals(nameOf(decl))) {
                        continue;
                    }
                    PsiElement token = nameToken(decl);
                    if (token != null) {
                        targets.add(token);
                    }
                }
            }
            if (targets.isEmpty()) {
                return null;
            }
            LOG.info("MOXIEMARK iface-method " + name + " targets " + targets.size());
            return NavigationGutterIconBuilder.create(AllIcons.Gutter.ImplementedMethod)
                    .setTargets(targets)
                    .setTooltipText("implemented by")
                    .createLineMarkerInfo(element);
        }
        return null;
    }

    /** The declaration a name belongs to: the first TYPE_DECL, FUNC_DECL or FIELD above it. */
    private static @Nullable PsiElement enclosingDecl(PsiElement leaf) {
        PsiElement up = leaf.getParent();
        for (int depth = 0; depth < 5 && up != null && up.getNode() != null; depth++) {
            IElementType t = up.getNode().getElementType();
            if (t == MoxieElementTypes.TYPE_DECL || t == MoxieElementTypes.FUNC_DECL
                    || t == MoxieElementTypes.FIELD) {
                return up;
            }
            up = up.getParent();
        }
        return null;
    }

    /** Method names declared with a receiver of this type, in the package. */
    private static Set<String> structMethods(List<PsiFile> pkg, String typeName) {
        Set<String> out = new LinkedHashSet<>();
        for (PsiFile f : pkg) {
            for (PsiElement decl : descendants(f, MoxieElementTypes.FUNC_DECL)) {
                PsiElement recv = receiverOf(decl);
                if (recv == null || !typeName.equals(receiverTypeName(recv))) {
                    continue;
                }
                String name = nameOf(decl);
                if (name != null) {
                    out.add(name);
                }
            }
        }
        return out;
    }

    /** The methods an interface requires, following embedded interfaces. */
    private static void interfaceMethods(PsiFile context, PsiElement decl, Set<String> out,
                                         Set<String> visited) {
        String name = nameOf(decl);
        if (name == null || !visited.add(name)) {
            return;
        }
        for (PsiElement field : descendants(decl, MoxieElementTypes.FIELD)) {
            String m = nameOf(field);
            if (m != null && !m.isEmpty()) {
                out.add(m);
                continue;
            }
            // An embedded interface: no name of its own, so follow its type.
            String embedded = firstTypeName(field);
            if (embedded == null) {
                continue;
            }
            for (PsiFile f : packageFiles(context)) {
                for (PsiElement other : descendants(f, MoxieElementTypes.TYPE_DECL)) {
                    if ("interface".equals(bodyKind(other)) && embedded.equals(nameOf(other))) {
                        interfaceMethods(f, other, out, visited);
                    }
                }
            }
        }
    }

    /** The first type name inside an embedded field, or null. */
    private static @Nullable String firstTypeName(PsiElement field) {
        for (PsiElement e : PsiTreeUtil.findChildrenOfType(field, PsiElement.class)) {
            if (e.getNode() != null && e.getNode().getElementType() == MoxieTokens.IDENTIFIER) {
                return e.getText();
            }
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
        while (start > 0 && (Character.isLetterOrDigit(head.charAt(start - 1)) || head.charAt(start - 1) == '_')) {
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
            if (t == MoxieElementTypes.INTERFACE_TYPE) {
                return "interface";
            }
            if (t == MoxieElementTypes.STRUCT_TYPE) {
                return "struct";
            }
        }
        // The parser does not always wrap the body keyword, so fall back to the
        // keyword token itself: `type E struct{` carries STRUCT as a direct child.
        for (PsiElement child = typeDecl.getFirstChild(); child != null; child = child.getNextSibling()) {
            if (child.getNode() == null) {
                continue;
            }
            IElementType t = child.getNode().getElementType();
            if (t == MoxieTokens.INTERFACE) {
                return "interface";
            }
            if (t == MoxieTokens.STRUCT) {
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

    /** True when the element sits inside an interface body. */
    private static boolean insideInterface(PsiElement element) {
        for (PsiElement up = element.getParent(); up != null; up = up.getParent()) {
            if (up.getNode() == null) {
                return false;
            }
            IElementType t = up.getNode().getElementType();
            if (t == MoxieElementTypes.TYPE_DECL) {
                return "interface".equals(bodyKind(up));
            }
            if (t == MoxieElementTypes.FUNC_DECL) {
                return false;
            }
        }
        return false;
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

    private static List<PsiFile> packageFiles(PsiFile context) {
        List<PsiFile> files = new ArrayList<>();
        VirtualFile vf = context.getVirtualFile();
        VirtualFile dir = vf == null ? null : vf.getParent();
        if (dir == null) {
            return files;
        }
        PsiManager manager = PsiManager.getInstance(context.getProject());
        VirtualFile[] children = dir.getChildren();
        if (children == null) {
            return files;
        }
        for (VirtualFile child : children) {
            if (child.isDirectory() || !child.getName().endsWith(".mx")) {
                continue;
            }
            PsiFile f = manager.findFile(child);
            if (f != null) {
                files.add(f);
            }
        }
        return files;
    }

    private static List<PsiElement> descendants(PsiElement file, IElementType kind) {
        List<PsiElement> out = new ArrayList<>();
        for (PsiElement e : PsiTreeUtil.findChildrenOfType(file, PsiElement.class)) {
            if (e.getNode() != null && e.getNode().getElementType() == kind) {
                out.add(e);
            }
        }
        return out;
    }

    private static @Nullable String nameOf(PsiElement element) {
        PsiElement token = nameToken(element);
        return token == null ? null : token.getText();
    }

    /** The name token of a declaration: its NAME_DECL, or its first identifier. */
    private static @Nullable PsiElement nameToken(PsiElement element) {
        for (PsiElement child = element.getFirstChild(); child != null; child = child.getNextSibling()) {
            if (child.getNode() == null) {
                continue;
            }
            if (child.getNode().getElementType() == MoxieElementTypes.NAME_DECL) {
                PsiElement inner = nameToken(child);
                return inner == null ? child : inner;
            }
            if (child.getNode().getElementType() == MoxieTokens.IDENTIFIER) {
                return child;
            }
        }
        return null;
    }
}
