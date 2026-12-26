package dev.moxie.ij.index;

/** One package-scope declaration, as the index remembers it. */
public final class MoxieDecl {
    public enum Kind { TYPE, FUNC, BINDING }

    public final Kind kind;
    public final String path;
    public final int offset;

    public MoxieDecl(Kind kind, String path, int offset) {
        this.kind = kind;
        this.path = path;
        this.offset = offset;
    }
}
