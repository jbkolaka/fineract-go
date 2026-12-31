package corehttp

import "io"

type HTTPRequest interface {
	Body() io.ReadCloser
}
