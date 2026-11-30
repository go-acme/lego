package soap

import (
	"encoding/xml"
	"fmt"
)

const (
	statusOK    = "ok"
	statusError = "error"
)

const envelopeNS = "http://schemas.xmlsoap.org/soap/envelope/"

// Envelope a SOAP request envelope.
type Envelope struct {
	XMLName xml.Name `xml:"soap:Envelope"`
	SOAPNS  string   `xml:"xmlns:soap,attr"`
	Body    Body     `xml:"soap:Body"`
}

// Body the body of a SOAP request.
type Body struct {
	Content any
}

func newEnvelope(content any) Envelope {
	return Envelope{SOAPNS: envelopeNS, Body: Body{Content: content}}
}

// ResponseEnvelope a SOAP response envelope.
type ResponseEnvelope[T any] struct {
	Body ResponseBody[T] `xml:"Body"`
}

// ResponseBody the body of a SOAP response.
type ResponseBody[T any] struct {
	Fault     *Fault        `xml:"Fault"`
	Container *Container[T] `xml:",any"`
}

// Container the `*_Container` element of a response.
type Container[T any] struct {
	Response Response[T] `xml:"response"`
}

// Response the generic response of all commands.
type Response[T any] struct {
	Status string    `xml:"status"`
	Data   *T        `xml:"data"`
	Error  *APIError `xml:"error"`
}

// Fault a SOAP fault.
type Fault struct {
	Code    string `xml:"faultcode"`
	Message string `xml:"faultstring"`
}

func (f *Fault) Error() string {
	return fmt.Sprintf("SOAP fault: %s: %s", f.Code, f.Message)
}

// APIError an error returned by the API.
type APIError struct {
	Message string    `xml:"errormsg"`
	Code    ErrorCode `xml:"errorcode"`
}

// ErrorCode the error code of an [APIError].
type ErrorCode struct {
	Major int `xml:"major"`
	Minor int `xml:"minor"`
}

func (a *APIError) Error() string {
	return fmt.Sprintf("major: %d, minor: %d, message: %s", a.Code.Major, a.Code.Minor, a.Message)
}

// Login the `Login` command.
type Login struct {
	XMLName  xml.Name `xml:"ns:Login"`
	NS       string   `xml:"xmlns:ns,attr"`
	Login    string   `xml:"login"`
	Password string   `xml:"password"`
}

// LoginData the data of the `Login` response.
type LoginData struct {
	SSID string `xml:"ssid"`
}

// DomainsList the `Domains_List` command.
type DomainsList struct {
	XMLName xml.Name `xml:"ns:Domains_List"`
	NS      string   `xml:"xmlns:ns,attr"`
	SSID    string   `xml:"ssid"`
}

// DomainsListData the data of the `Domains_List` response.
type DomainsListData struct {
	Count   int      `xml:"count"`
	Domains []Domain `xml:"domains"`
}

// Domain a domain of the account.
type Domain struct {
	Name      string `xml:"name"`
	Expire    string `xml:"expire"`
	Autorenew int    `xml:"autorenew"`
}

// GetDNSZone the `Get_DNS_Zone` command.
type GetDNSZone struct {
	XMLName xml.Name `xml:"ns:Get_DNS_Zone"`
	NS      string   `xml:"xmlns:ns,attr"`
	SSID    string   `xml:"ssid"`
	Domain  string   `xml:"domain"`
}

// GetDNSZoneData the data of the `Get_DNS_Zone` response.
type GetDNSZoneData struct {
	Domain  string   `xml:"domain"`
	Records []Record `xml:"records"`
}

// Record a DNS record.
type Record struct {
	ID       string `xml:"id,omitempty"`
	Name     string `xml:"name,omitempty"`
	Type     string `xml:"type,omitempty"`
	Content  string `xml:"content,omitempty"`
	Priority int    `xml:"prio,omitempty"`
	TTL      int    `xml:"ttl,omitempty"`
}

// AddDNSRecord the `Add_DNS_Record` command.
type AddDNSRecord struct {
	XMLName xml.Name `xml:"ns:Add_DNS_Record"`
	NS      string   `xml:"xmlns:ns,attr"`
	SSID    string   `xml:"ssid"`
	Domain  string   `xml:"domain"`
	Record  Record   `xml:"record"`
}

// ModifyDNSRecord the `Modify_DNS_Record` command.
type ModifyDNSRecord struct {
	XMLName xml.Name `xml:"ns:Modify_DNS_Record"`
	NS      string   `xml:"xmlns:ns,attr"`
	SSID    string   `xml:"ssid"`
	Domain  string   `xml:"domain"`
	Record  Record   `xml:"record"`
}

// DeleteDNSRecord the `Delete_DNS_Record` command.
type DeleteDNSRecord struct {
	XMLName xml.Name        `xml:"ns:Delete_DNS_Record"`
	NS      string          `xml:"xmlns:ns,attr"`
	SSID    string          `xml:"ssid"`
	Domain  string          `xml:"domain"`
	Record  RecordReference `xml:"record"`
}

// RecordReference a reference to a DNS record.
type RecordReference struct {
	ID string `xml:"id"`
}

// AddDNSRecordData the data of the `Add_DNS_Record` response.
type AddDNSRecordData struct {
	Domain   string `xml:"domain"`
	RecordID string `xml:"record_id"`
}

// Empty the data of commands without data.
type Empty struct{}
