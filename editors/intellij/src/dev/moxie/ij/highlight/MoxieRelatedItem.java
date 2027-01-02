package dev.moxie.ij.highlight;

import com.intellij.navigation.GotoRelatedItem;
import com.intellij.psi.PsiElement;

/**
 * One entry in a gutter mark's popup, shown as `Name (in path)`.
 *
 * <p>The default presents the element's own text, so a list of four implementations
 * read as four bare type names - no way to tell `T` in this package from `T` in another.
 */
final class MoxieRelatedItem extends GotoRelatedItem {

    private final String name;
    private final String container;

    MoxieRelatedItem(PsiElement element, String name, String container) {
        super(element);
        this.name = name;
        this.container = container;
    }

    @Override
    public String getCustomName() {
        return name;
    }

    @Override
    public String getCustomContainerName() {
        return container;
    }
}
