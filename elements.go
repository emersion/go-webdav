package webdav

import (
	"encoding/xml"

	"github.com/emersion/go-webdav/internal"
)

var (
	principalAlternateURISetName = xml.Name{"DAV:", "alternate-URI-set"}
	groupMembershipName          = xml.Name{"DAV:", "group-membership"}
)

// https://datatracker.ietf.org/doc/html/rfc3744#section-4.1
type principalAlternateURISet struct {
	XMLName xml.Name        `xml:"DAV: alternate-URI-set"`
	Hrefs   []internal.Href `xml:"href"`
}

// https://datatracker.ietf.org/doc/html/rfc3744#section-4.4
type groupMembership struct {
	XMLName xml.Name        `xml:"DAV: group-membership"`
	Hrefs   []internal.Href `xml:"href"`
}
