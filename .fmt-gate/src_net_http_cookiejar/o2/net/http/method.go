package http

import "moxieout/moxierun"

var MethodGet = moxierun.Lit("GET")

var MethodHead = moxierun.Lit("HEAD")

var MethodPost = moxierun.Lit("POST")

var MethodPut = moxierun.Lit("PUT")

var MethodPatch = moxierun.Lit("PATCH")

var MethodDelete = moxierun.Lit("DELETE")

var MethodConnect = moxierun.Lit("CONNECT")

var MethodOptions = moxierun.Lit("OPTIONS")

var MethodTrace = moxierun.Lit("TRACE")
