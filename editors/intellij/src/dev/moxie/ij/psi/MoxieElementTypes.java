package dev.moxie.ij.psi;

import com.intellij.psi.tree.IElementType;

/** The node kinds of the Moxie tree. */
public final class MoxieElementTypes {
    private MoxieElementTypes() {}

    public static IElementType type(String name) {
        return new MoxieElementType(name);
    }

    public static final IElementType PACKAGE_CLAUSE = type("PACKAGE_CLAUSE");
    public static final IElementType IMPORT_DECL = type("IMPORT_DECL");
    public static final IElementType IMPORT_SPEC = type("IMPORT_SPEC");
    public static final IElementType TYPE_DECL = type("TYPE_DECL");
    public static final IElementType TYPE_SPEC = type("TYPE_SPEC");
    public static final IElementType VAR_DECL = type("VAR_DECL");
    public static final IElementType CONST_DECL = type("CONST_DECL");
    public static final IElementType ENUM_DECL = type("ENUM_DECL");
    public static final IElementType ENUM_ENTRY = type("ENUM_ENTRY");
    public static final IElementType VALUE_SPEC = type("VALUE_SPEC");
    public static final IElementType FUNC_DECL = type("FUNC_DECL");
    public static final IElementType FUNC_LIT = type("FUNC_LIT");
    public static final IElementType FUNC_SIG = type("FUNC_SIG");
    public static final IElementType RECEIVER = type("RECEIVER");
    public static final IElementType PARAM_LIST = type("PARAM_LIST");
    public static final IElementType PARAM = type("PARAM");
    public static final IElementType RESULT_LIST = type("RESULT_LIST");
    public static final IElementType RESULT = type("RESULT");

    public static final IElementType BLOCK = type("BLOCK");
    public static final IElementType IF_STMT = type("IF_STMT");
    public static final IElementType FOR_STMT = type("FOR_STMT");
    public static final IElementType RANGE_CLAUSE = type("RANGE_CLAUSE");
    public static final IElementType SWITCH_STMT = type("SWITCH_STMT");
    public static final IElementType SELECT_STMT = type("SELECT_STMT");
    public static final IElementType CASE_CLAUSE = type("CASE_CLAUSE");
    public static final IElementType COMM_CLAUSE = type("COMM_CLAUSE");
    public static final IElementType RETURN_STMT = type("RETURN_STMT");
    public static final IElementType ASSIGN_STMT = type("ASSIGN_STMT");
    public static final IElementType SHORT_VAR_DECL = type("SHORT_VAR_DECL");
    public static final IElementType EXPR_STMT = type("EXPR_STMT");
    public static final IElementType LABELED_STMT = type("LABELED_STMT");
    public static final IElementType SEND_STMT = type("SEND_STMT");
    public static final IElementType BRANCH_STMT = type("BRANCH_STMT");
    public static final IElementType GO_STMT = type("GO_STMT");

    public static final IElementType TYPE_EXPR = type("TYPE_EXPR");
    public static final IElementType SLICE_TYPE = type("SLICE_TYPE");
    public static final IElementType ARRAY_TYPE = type("ARRAY_TYPE");
    public static final IElementType CHAN_TYPE = type("CHAN_TYPE");
    public static final IElementType MAP_TYPE = type("MAP_TYPE");
    public static final IElementType POINTER_TYPE = type("POINTER_TYPE");
    public static final IElementType FUNC_TYPE = type("FUNC_TYPE");
    public static final IElementType STRUCT_TYPE = type("STRUCT_TYPE");
    public static final IElementType INTERFACE_TYPE = type("INTERFACE_TYPE");
    public static final IElementType FIELD_LIST = type("FIELD_LIST");
    public static final IElementType FIELD = type("FIELD");

    public static final IElementType EXPR = type("EXPR");
    public static final IElementType LITERAL = type("LITERAL");
    public static final IElementType COMPOSITE_LIT = type("COMPOSITE_LIT");
    public static final IElementType SLICE_SIZE = type("SLICE_SIZE");
    public static final IElementType CHAN_SIZE = type("CHAN_SIZE");
    public static final IElementType CALL_EXPR = type("CALL_EXPR");
    public static final IElementType ARG_LIST = type("ARG_LIST");
    public static final IElementType SELECTOR_EXPR = type("SELECTOR_EXPR");
    public static final IElementType INDEX_EXPR = type("INDEX_EXPR");
    public static final IElementType UNARY_EXPR = type("UNARY_EXPR");
    public static final IElementType BINARY_EXPR = type("BINARY_EXPR");
    public static final IElementType CONCAT_EXPR = type("CONCAT_EXPR");

    /** A declaration name, so the structure view and references have a target. */
    public static final IElementType NAME_DECL = type("NAME_DECL");
    public static final IElementType TYPE_REF = type("TYPE_REF");
}
