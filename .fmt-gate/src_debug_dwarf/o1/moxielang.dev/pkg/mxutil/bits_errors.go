package mxutil

var overflowError error

var divideError error

func ensureOverflowError() (err error) { return overflowError }

func ensureDivideError() (err error) { return divideError }
