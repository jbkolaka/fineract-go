package api

import (
	"net/url"
)

// MutableUriInfo wraps a UriInfo and allows additional query parameters to be
// added.
type MutableUriInfo struct {
	delegate                  URIInfo
	additionalQueryParameters url.Values
}

func NewMutableUriInfo(delegate URIInfo) *MutableUriInfo {
	return &MutableUriInfo{
		delegate:                  delegate,
		additionalQueryParameters: make(url.Values),
	}
}

// AdditionalQueryParameters returns the additional query parameters.
func (u *MutableUriInfo) AdditionalQueryParameters() url.Values {
	return u.additionalQueryParameters
}

// QueryParameters returns the query parameters with the additional parameters
// merged in.
func (u *MutableUriInfo) QueryParameters() url.Values {
	return u.fillAdditionalQueryParameters(u.delegate.QueryParameters())
}

func (u *MutableUriInfo) fillAdditionalQueryParameters(queryParameters url.Values) url.Values {
	newQueryParameters := make(url.Values, len(queryParameters)+len(u.additionalQueryParameters))
	for k, v := range queryParameters {
		newQueryParameters[k] = append([]string(nil), v...)
	}
	for k, v := range u.additionalQueryParameters {
		newQueryParameters[k] = append(newQueryParameters[k], v...)
	}
	return newQueryParameters
}

// AddAdditionalQueryParameter adds an additional query parameter.
func (u *MutableUriInfo) AddAdditionalQueryParameter(key, value string) {
	u.additionalQueryParameters.Add(key, value)
}

// PutAdditionalQueryParameter sets an additional query parameter.
func (u *MutableUriInfo) PutAdditionalQueryParameter(key string, values []string) {
	u.additionalQueryParameters[key] = values
}

// Path returns the path.
func (u *MutableUriInfo) Path() string {
	return u.delegate.Path()
}

// PathSegments returns the path segments.
func (u *MutableUriInfo) PathSegments() []PathSegment {
	return u.delegate.PathSegments()
}

// RequestURI returns the request URI.
func (u *MutableUriInfo) RequestURI() string {
	return u.delegate.RequestURI()
}

// AbsolutePath returns the absolute path.
func (u *MutableUriInfo) AbsolutePath() string {
	return u.delegate.AbsolutePath()
}

// BaseURI returns the base URI.
func (u *MutableUriInfo) BaseURI() string {
	return u.delegate.BaseURI()
}

// PathParameters returns the path parameters.
func (u *MutableUriInfo) PathParameters() url.Values {
	return u.delegate.PathParameters()
}

// MatchedURIs returns the matched URIs.
func (u *MutableUriInfo) MatchedURIs() []string {
	return u.delegate.MatchedURIs()
}

// MatchedResources returns the matched resources.
func (u *MutableUriInfo) MatchedResources() []interface{} {
	return u.delegate.MatchedResources()
}

// PathSegment represents a path segment.
type PathSegment struct {
	Path string
}

// URIInfo is a minimal JAX-RS UriInfo.
type URIInfo interface {
	QueryParameters() url.Values
	Path() string
	PathSegments() []PathSegment
	RequestURI() string
	AbsolutePath() string
	BaseURI() string
	PathParameters() url.Values
	MatchedURIs() []string
	MatchedResources() []interface{}
}
