package http

import "moxieout/moxierun"

var StatusContinue int32 = 100

var StatusSwitchingProtocols int32 = 101

var StatusProcessing int32 = 102

var StatusEarlyHints int32 = 103

var StatusOK int32 = 200

var StatusCreated int32 = 201

var StatusAccepted int32 = 202

var StatusNonAuthoritativeInfo int32 = 203

var StatusNoContent int32 = 204

var StatusResetContent int32 = 205

var StatusPartialContent int32 = 206

var StatusMultiStatus int32 = 207

var StatusAlreadyReported int32 = 208

var StatusIMUsed int32 = 226

var StatusMultipleChoices int32 = 300

var StatusMovedPermanently int32 = 301

var StatusFound int32 = 302

var StatusSeeOther int32 = 303

var StatusNotModified int32 = 304

var StatusUseProxy int32 = 305

var _ int32 = 306

var StatusTemporaryRedirect int32 = 307

var StatusPermanentRedirect int32 = 308

var StatusBadRequest int32 = 400

var StatusUnauthorized int32 = 401

var StatusPaymentRequired int32 = 402

var StatusForbidden int32 = 403

var StatusNotFound int32 = 404

var StatusMethodNotAllowed int32 = 405

var StatusNotAcceptable int32 = 406

var StatusProxyAuthRequired int32 = 407

var StatusRequestTimeout int32 = 408

var StatusConflict int32 = 409

var StatusGone int32 = 410

var StatusLengthRequired int32 = 411

var StatusPreconditionFailed int32 = 412

var StatusRequestEntityTooLarge int32 = 413

var StatusRequestURITooLong int32 = 414

var StatusUnsupportedMediaType int32 = 415

var StatusRequestedRangeNotSatisfiable int32 = 416

var StatusExpectationFailed int32 = 417

var StatusTeapot int32 = 418

var StatusMisdirectedRequest int32 = 421

var StatusUnprocessableEntity int32 = 422

var StatusLocked int32 = 423

var StatusFailedDependency int32 = 424

var StatusTooEarly int32 = 425

var StatusUpgradeRequired int32 = 426

var StatusPreconditionRequired int32 = 428

var StatusTooManyRequests int32 = 429

var StatusRequestHeaderFieldsTooLarge int32 = 431

var StatusUnavailableForLegalReasons int32 = 451

var StatusInternalServerError int32 = 500

var StatusNotImplemented int32 = 501

var StatusBadGateway int32 = 502

var StatusServiceUnavailable int32 = 503

var StatusGatewayTimeout int32 = 504

var StatusHTTPVersionNotSupported int32 = 505

var StatusVariantAlsoNegotiates int32 = 506

var StatusInsufficientStorage int32 = 507

var StatusLoopDetected int32 = 508

var StatusNotExtended int32 = 510

var StatusNetworkAuthenticationRequired int32 = 511

func StatusText(code int32) (rb []byte) {
	switch code {
	case StatusContinue:
		return moxierun.Lit("Continue")
	case StatusSwitchingProtocols:
		return moxierun.Lit("Switching Protocols")
	case StatusProcessing:
		return moxierun.Lit("Processing")
	case StatusEarlyHints:
		return moxierun.Lit("Early Hints")
	case StatusOK:
		return moxierun.Lit("OK")
	case StatusCreated:
		return moxierun.Lit("Created")
	case StatusAccepted:
		return moxierun.Lit("Accepted")
	case StatusNonAuthoritativeInfo:
		return moxierun.Lit("Non-Authoritative Information")
	case StatusNoContent:
		return moxierun.Lit("No Content")
	case StatusResetContent:
		return moxierun.Lit("Reset Content")
	case StatusPartialContent:
		return moxierun.Lit("Partial Content")
	case StatusMultiStatus:
		return moxierun.Lit("Multi-Status")
	case StatusAlreadyReported:
		return moxierun.Lit("Already Reported")
	case StatusIMUsed:
		return moxierun.Lit("IM Used")
	case StatusMultipleChoices:
		return moxierun.Lit("Multiple Choices")
	case StatusMovedPermanently:
		return moxierun.Lit("Moved Permanently")
	case StatusFound:
		return moxierun.Lit("Found")
	case StatusSeeOther:
		return moxierun.Lit("See Other")
	case StatusNotModified:
		return moxierun.Lit("Not Modified")
	case StatusUseProxy:
		return moxierun.Lit("Use Proxy")
	case StatusTemporaryRedirect:
		return moxierun.Lit("Temporary Redirect")
	case StatusPermanentRedirect:
		return moxierun.Lit("Permanent Redirect")
	case StatusBadRequest:
		return moxierun.Lit("Bad Request")
	case StatusUnauthorized:
		return moxierun.Lit("Unauthorized")
	case StatusPaymentRequired:
		return moxierun.Lit("Payment Required")
	case StatusForbidden:
		return moxierun.Lit("Forbidden")
	case StatusNotFound:
		return moxierun.Lit("Not Found")
	case StatusMethodNotAllowed:
		return moxierun.Lit("Method Not Allowed")
	case StatusNotAcceptable:
		return moxierun.Lit("Not Acceptable")
	case StatusProxyAuthRequired:
		return moxierun.Lit("Proxy Authentication Required")
	case StatusRequestTimeout:
		return moxierun.Lit("Request Timeout")
	case StatusConflict:
		return moxierun.Lit("Conflict")
	case StatusGone:
		return moxierun.Lit("Gone")
	case StatusLengthRequired:
		return moxierun.Lit("Length Required")
	case StatusPreconditionFailed:
		return moxierun.Lit("Precondition Failed")
	case StatusRequestEntityTooLarge:
		return moxierun.Lit("Request Entity Too Large")
	case StatusRequestURITooLong:
		return moxierun.Lit("Request URI Too Long")
	case StatusUnsupportedMediaType:
		return moxierun.Lit("Unsupported Media Type")
	case StatusRequestedRangeNotSatisfiable:
		return moxierun.Lit("Requested Range Not Satisfiable")
	case StatusExpectationFailed:
		return moxierun.Lit("Expectation Failed")
	case StatusTeapot:
		return moxierun.Lit("I'm a teapot")
	case StatusMisdirectedRequest:
		return moxierun.Lit("Misdirected Request")
	case StatusUnprocessableEntity:
		return moxierun.Lit("Unprocessable Entity")
	case StatusLocked:
		return moxierun.Lit("Locked")
	case StatusFailedDependency:
		return moxierun.Lit("Failed Dependency")
	case StatusTooEarly:
		return moxierun.Lit("Too Early")
	case StatusUpgradeRequired:
		return moxierun.Lit("Upgrade Required")
	case StatusPreconditionRequired:
		return moxierun.Lit("Precondition Required")
	case StatusTooManyRequests:
		return moxierun.Lit("Too Many Requests")
	case StatusRequestHeaderFieldsTooLarge:
		return moxierun.Lit("Request Header Fields Too Large")
	case StatusUnavailableForLegalReasons:
		return moxierun.Lit("Unavailable For Legal Reasons")
	case StatusInternalServerError:
		return moxierun.Lit("Internal Server Error")
	case StatusNotImplemented:
		return moxierun.Lit("Not Implemented")
	case StatusBadGateway:
		return moxierun.Lit("Bad Gateway")
	case StatusServiceUnavailable:
		return moxierun.Lit("Service Unavailable")
	case StatusGatewayTimeout:
		return moxierun.Lit("Gateway Timeout")
	case StatusHTTPVersionNotSupported:
		return moxierun.Lit("HTTP Version Not Supported")
	case StatusVariantAlsoNegotiates:
		return moxierun.Lit("Variant Also Negotiates")
	case StatusInsufficientStorage:
		return moxierun.Lit("Insufficient Storage")
	case StatusLoopDetected:
		return moxierun.Lit("Loop Detected")
	case StatusNotExtended:
		return moxierun.Lit("Not Extended")
	case StatusNetworkAuthenticationRequired:
		return moxierun.Lit("Network Authentication Required")
	default:
		return moxierun.Lit("")
	}
	panic("moxie: unreachable")
}
