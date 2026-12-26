// Copyright 2016 Qiang Xue. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package is

import (
	"math"
	"strings"
	"testing"

	"github.com/asaskevich/govalidator"
	"github.com/go-ozzo/ozzo-validation/v4"
	"github.com/stretchr/testify/assert"
)

func TestAll(t *testing.T) {
	domainLabel := strings.Repeat("a", 63)
	domain255 := domainLabel + "." + domainLabel + "." + domainLabel + "." + strings.Repeat("a", 63)
	origin255 := "https://" + strings.Repeat("a", 247)

	tests := []struct {
		tag            string
		rule           validation.Rule
		valid, invalid string
		err            string
	}{
		{"Email", Email, "test@example.com", "example.com", "must be a valid email address"},
		{"EmailFormat", EmailFormat, "test@example.com", "example.com", "must be a valid email address"},
		{"URL", URL, "http://example.com", "examplecom", "must be a valid URL"},
		{"RequestURL", RequestURL, "http://example.com", "examplecom", "must be a valid request URL"},
		{"RequestURI", RequestURI, "http://example.com", "examplecom", "must be a valid request URI"},
		{"Alpha", Alpha, "abcd", "ab12", "must contain English letters only"},
		{"Digit", Digit, "123", "12ab", "must contain digits only"},
		{"Alphanumeric", Alphanumeric, "abc123", "abc.123", "must contain English letters and digits only"},
		{"UTFLetter", UTFLetter, "ａｂｃ", "１２３", "must contain unicode letter characters only"},
		{"UTFDigit", UTFDigit, "１２３", "ａｂｃ", "must contain unicode decimal digits only"},
		{"UTFNumeric", UTFNumeric, "１２３", "ａｂｃ.１２３", "must contain unicode number characters only"},
		{"UTFLetterNumeric", UTFLetterNumeric, "ａｂｃ１２３", "ａｂｃ.１２３", "must contain unicode letters and numbers only"},
		{"LowerCase", LowerCase, "ａｂc", "Aｂｃ", "must be in lower case"},
		{"UpperCase", UpperCase, "ABC", "ABｃ", "must be in upper case"},
		{"IP", IP, "74.125.19.99", "74.125.19.999", "must be a valid IP address"},
		{"IPv4", IPv4, "74.125.19.99", "2001:4860:0:2001::68", "must be a valid IPv4 address"},
		{"IPv6", IPv6, "2001:4860:0:2001::68", "74.125.19.99", "must be a valid IPv6 address"},
		{"MAC", MAC, "0123.4567.89ab", "74.125.19.99", "must be a valid MAC address"},
		{"Subdomain", Subdomain, "example-subdomain", "example.com", "must be a valid subdomain"},
		{"Domain", Domain, "example-domain.com", "localhost", "must be a valid domain"},
		{"Domain", Domain, "example-domain.com", strings.Repeat("a", 256), "must be a valid domain"},
		{"Domain_max_length", Domain, domain255, domain255 + "a", "must be a valid domain"},
		{"Domain_idn_punycode", Domain, "example.xn--p1ai", "example. xn--p1ai", "must be a valid domain"},
		{"Domain_idn_punycode_upper", Domain, "example.XN--P1AI", "example. XN--P1AI", "must be a valid domain"},
		{"Domain_idn_punycode_mixed", Domain, "example.xn--P1AI", "example.xn--", "must be a valid domain"},
		{"DNSName", DNSName, "example.com", "abc%", "must be a valid DNS name"},
		{"Host", Host, "example.com", "abc%", "must be a valid IP address or DNS name"},
		{"Port", Port, "123", "99999", "must be a valid port number"},
		{"Latitude", Latitude, "23.123", "100", "must be a valid latitude"},
		{"Longitude", Longitude, "123.123", "abc", "must be a valid longitude"},
		{"SSN", SSN, "100-00-1000", "100-0001000", "must be a valid social security number"},
		{"Semver", Semver, "1.0.0", "1.0.0.0", "must be a valid semantic version"},
		{"ISBN", ISBN, "1-61729-085-8", "1-61729-085-81", "must be a valid ISBN"},
		{"ISBN10", ISBN10, "1-61729-085-8", "1-61729-085-81", "must be a valid ISBN-10"},
		{"ISBN13", ISBN13, "978-4-87311-368-5", "978-4-87311-368-a", "must be a valid ISBN-13"},
		{"UUID", UUID, "a987fbc9-4bed-3078-cf07-9141ba07c9f1", "a987fbc9-4bed-3078-cf07-9141ba07c9f3a", "must be a valid UUID"},
		{"UUIDv3", UUIDv3, "b987fbc9-4bed-3078-cf07-9141ba07c9f3", "b987fbc9-4bed-4078-cf07-9141ba07c9f3", "must be a valid UUID v3"},
		{"UUIDv4", UUIDv4, "57b73598-8764-4ad0-a76a-679bb6640eb1", "b987fbc9-4bed-3078-cf07-9141ba07c9f3", "must be a valid UUID v4"},
		{"UUIDv5", UUIDv5, "987fbc97-4bed-5078-af07-9141ba07c9f3", "b987fbc9-4bed-3078-cf07-9141ba07c9f3", "must be a valid UUID v5"},
		{"UUIDv7", UUIDv7, "01890a5d-a4cc-7b6b-8000-000000000000", "b987fbc9-4bed-3078-cf07-9141ba07c9f3", "must be a valid UUID v7"},
		{"UUIDv7_not_a_uuid", UUIDv7, "01890a5d-a4cc-7b6b-9000-000000000000", "not-a-uuid", "must be a valid UUID v7"},
		{"UUIDv7_invalid_variant", UUIDv7, "01890a5d-a4cc-7b6b-a000-000000000000", "01890a5d-a4cc-7b6b-c000-000000000000", "must be a valid UUID v7"},
		{"UUIDv7_variant_b", UUIDv7, "01890a5d-a4cc-7b6b-b000-000000000000", "57b73598-8764-4ad0-a76a-679bb6640eb1", "must be a valid UUID v7"},
		{"ULID", ULID, "01ARZ3NDEKTSV4RRFFQ69G5FAV", "not-a-ulid", "must be a valid ULID"},
		{"MongoID", MongoID, "507f1f77bcf86cd799439011", "507f1f77bcf86cd79943901", "must be a valid hex-encoded MongoDB ObjectId"},
		{"CreditCard", CreditCard, "375556917985515", "375556917985516", "must be a valid credit card number"},
		{"JSON", JSON, "[1, 2]", "[1, 2,]", "must be in valid JSON format"},
		{"ASCII", ASCII, "abc", "ａabc", "must contain ASCII characters only"},
		{"PrintableASCII", PrintableASCII, "abc", "ａabc", "must contain printable ASCII characters only"},
		{"E164", E164, "+19251232233", "+00124222333", "must be a valid E164 number"},
		{"CountryCode2", CountryCode2, "US", "XY", "must be a valid two-letter country code"},
		{"CountryCode3", CountryCode3, "USA", "XYZ", "must be a valid three-letter country code"},
		{"CurrencyCode", CurrencyCode, "USD", "USS", "must be valid ISO 4217 currency code"},
		{"DialString", DialString, "localhost.local:1", "localhost.loc:100000", "must be a valid dial string"},
		{"DataURI", DataURI, "data:image/png;base64,TG9yZW0gaXBzdW0gZG9sb3Igc2l0IGFtZXQsIGNvbnNlY3RldHVyIGFkaXBpc2NpbmcgZWxpdC4=", "image/gif;base64,U3VzcGVuZGlzc2UgbGVjdHVzIGxlbw==", "must be a Base64-encoded data URI"},
		{"Base64", Base64, "TG9yZW0gaXBzdW0gZG9sb3Igc2l0IGFtZXQsIGNvbnNlY3RldHVyIGFkaXBpc2NpbmcgZWxpdC4=", "image", "must be encoded in Base64"},
		{"Multibyte", Multibyte, "ａｂｃ", "abc", "must contain multibyte characters"},
		{"FullWidth", FullWidth, "３ー０", "abc", "must contain full-width characters"},
		{"HalfWidth", HalfWidth, "abc123い", "００１１", "must contain half-width characters"},
		{"VariableWidth", VariableWidth, "３ー０123", "abc", "must contain both full-width and half-width characters"},
		{"Hexadecimal", Hexadecimal, "FEF", "FTF", "must be a valid hexadecimal number"},
		{"HexColor", HexColor, "F00", "FTF", "must be a valid hexadecimal color code"},
		{"RGBColor", RGBColor, "rgb(100, 200, 1)", "abc", "must be a valid RGB color code"},
		{"Int", Int, "100", "1.1", "must be an integer number"},
		{"Float", Float, "1.1", "a.1", "must be a floating point number"},
		{"VariableWidth", VariableWidth, "", "", ""},
		{"Origin_https", Origin, "https://example.com", "example.com", "must be a valid origin"},
		{"Origin_port", Origin, "https://127.0.0.1:8080", "ws://example.com", "must be a valid origin"},
		{"Origin_http", Origin, "http://localhost", "ftp://example.com", "must be a valid origin"},
		{"Origin_subdomain", Origin, "https://sub.example.com", "https://", "must be a valid origin"},
		{"Origin_localhost_port", Origin, "http://localhost:3000", "https://-invalid.com", "must be a valid origin"},
		{"Origin_max_length", Origin, origin255, origin255 + "a", "must be a valid origin"},
		{"EnvVar", EnvVar, "PATH", "1VAR", "must be a valid environment variable name"},
		{"EnvVar_underscore", EnvVar, "_", "MY-VAR", "must be a valid environment variable name"},
		{"EnvVar_lowercase", EnvVar, "my_var_1", "MY VAR", "must be a valid environment variable name"},
		{"EnvVar_leading_underscore", EnvVar, "_foo9", "FOO=bar", "must be a valid environment variable name"},
		{"EnvVar_mixed_case", EnvVar, "Go_Path", "$HOME", "must be a valid environment variable name"},
		{"EnvVar_non_ascii", EnvVar, "VAR_X", "VARé", "must be a valid environment variable name"},
		{"EnvVar_trailing_newline", EnvVar, "A1", "PATH\n", "must be a valid environment variable name"},
		{"MIMEType", MIMEType, "text/html", "html", "must be a valid MIME type"},
		{"MIMEType_suffix", MIMEType, "application/vnd.api+json", "text/", "must be a valid MIME type"},
		{"MIMEType_param", MIMEType, "text/html; charset=utf-8", "/json", "must be a valid MIME type"},
		{"MIMEType_quoted_param", MIMEType, "text/plain;charset=\"utf-8\"", "text html", "must be a valid MIME type"},
		{"MIMEType_uppercase", MIMEType, "TEXT/HTML", "a/b/c", "must be a valid MIME type"},
		{"MIMEType_wildcard", MIMEType, "application/vnd.ms-excel", "*/*", "must be a valid MIME type"},
		{"MIMEType_multi_param", MIMEType, "multipart/form-data; boundary=abc; charset=utf-8", "text/html;;", "must be a valid MIME type"},
		{"MIMEType_leading_space", MIMEType, "image/png", " text/html", "must be a valid MIME type"},
		{"MIMEType_trailing_space", MIMEType, "image/svg+xml", "text/html ", "must be a valid MIME type"},
		{"MIMEType_bad_char", MIMEType, "application/x-www-form-urlencoded", "text/ht(ml", "must be a valid MIME type"},
		{"MIMEType_missing_value", MIMEType, "text/csv; header=present", "text/html; charset", "must be a valid MIME type"},
		{"MIMEType_subtype_wildcard", MIMEType, "text/plain", "text/*", "must be a valid MIME type"},
		{"MIMEType_star_in_subtype", MIMEType, "application/ld+json", "application/foo*bar", "must be a valid MIME type"},
		{"MIMEType_space_around_eq", MIMEType, "text/html; foo=\"a = b\"", "text/html; charset = utf-8", "must be a valid MIME type"},
		{"MIMEType_space_after_eq", MIMEType, "text/html;charset=utf-8", "text/html; charset= utf-8", "must be a valid MIME type"},
		{"MIMEType_space_before_eq", MIMEType, "text/html ; charset=utf-8", "text/html; charset =utf-8", "must be a valid MIME type"},
		{"MIMEType_trailing_semicolon", MIMEType, "text/plain; foo=\"a\\\"b\"", "text/html;", "must be a valid MIME type"},
		{"MIMEType_param_trailing_semicolon", MIMEType, "text/html; charset=utf-8", "text/html; charset=utf-8;", "must be a valid MIME type"},
		{"MIMEType_params_trailing_semicolon", MIMEType, "text/html; foo=bar; baz=qux", "text/html; foo=bar;", "must be a valid MIME type"},
		{"MIMEType_unterminated_quote", MIMEType, "text/html; foo=\"bar\"", "text/html; foo=\"bar", "must be a valid MIME type"},
		{"MIMEType_duplicate_param", MIMEType, "text/html; charset=utf-8", "text/html; charset=a; Charset=b", "must be a valid MIME type"},
	}

	for _, test := range tests {
		err := test.rule.Validate("")
		assert.Nil(t, err, test.tag)
		err = test.rule.Validate(test.valid)
		assert.Nil(t, err, test.tag)
		err = test.rule.Validate(&test.valid)
		assert.Nil(t, err, test.tag)
		err = test.rule.Validate(test.invalid)
		assertError(t, test.err, err, test.tag)
		err = test.rule.Validate(&test.invalid)
		assertError(t, test.err, err, test.tag)
	}
}

func TestCurrencyCode_ISO4217(t *testing.T) {
	tests := []struct {
		tag   string
		value string
		err   string
	}{
		// active codes added after govalidator's ISO4217List went stale (#206)
		{"VES_valid", "VES", ""},
		{"VED_valid", "VED", ""},
		{"MRU_valid", "MRU", ""},
		{"SLE_valid", "SLE", ""},
		{"XCG_valid", "XCG", ""},
		{"ZWG_valid", "ZWG", ""},
		// withdrawn / never-valid codes must still be rejected
		{"USS_withdrawn", "USS", "must be valid ISO 4217 currency code"},
		{"ANG_withdrawn", "ANG", "must be valid ISO 4217 currency code"},
		{"BGN_withdrawn", "BGN", "must be valid ISO 4217 currency code"},
		{"XYZ_unknown", "XYZ", "must be valid ISO 4217 currency code"},
	}
	for _, test := range tests {
		err := CurrencyCode.Validate(test.value)
		assertError(t, test.err, err, test.tag)
	}
}

func TestLatitudeLongitude_Numeric(t *testing.T) {
	tests := []struct {
		tag   string
		rule  validation.Rule
		value interface{}
		err   string
	}{
		{"Latitude_float64_valid", Latitude, float64(45.5), ""},
		{"Latitude_float64_boundary", Latitude, float64(90), ""},
		{"Latitude_float64_invalid", Latitude, float64(90.1), "must be a valid latitude"},
		{"Latitude_float32_valid", Latitude, float32(-90), ""},
		{"Latitude_float32_invalid", Latitude, float32(-90.1), "must be a valid latitude"},
		{"Longitude_float64_valid", Longitude, float64(-122.4), ""},
		{"Longitude_float64_boundary", Longitude, float64(180), ""},
		{"Longitude_float64_invalid", Longitude, float64(180.1), "must be a valid longitude"},
		{"Longitude_float32_valid", Longitude, float32(180), ""},
		{"Latitude_bytes_valid", Latitude, []byte("45.5"), ""},
		{"Latitude_bytes_invalid", Latitude, []byte("abc"), "must be a valid latitude"},
		{"Longitude_int_valid", Longitude, 45, ""},
		{"Longitude_int_invalid", Longitude, 200, "must be a valid longitude"},
		{"Longitude_int8_valid", Longitude, int8(-90), ""},
		{"Latitude_uint_valid", Latitude, uint(90), ""},
		{"Latitude_uint_invalid", Latitude, uint(91), "must be a valid latitude"},
		{"Longitude_wrong_type", Longitude, true, "must be either a string or byte slice"},
	}

	for _, test := range tests {
		err := test.rule.Validate(test.value)
		assertError(t, test.err, err, test.tag)
	}
}

func TestLatitudeLongitude_Error(t *testing.T) {
	r := Latitude.Error("bad lat")
	err := r.Validate(float64(100))
	if assert.NotNil(t, err) {
		assert.Equal(t, "bad lat", err.Error())
	}

	r2 := Longitude.ErrorObject(validation.NewError("code", "bad lng"))
	err2 := r2.Validate(float64(200))
	if assert.NotNil(t, err2) {
		assert.Equal(t, "bad lng", err2.Error())
		assert.Equal(t, "code", err2.(validation.Error).Code())
	}
}

type geoPosition struct {
	Latitude  float32
	Longitude float32
}

func TestLatitudeLongitude_StructField(t *testing.T) {
	g := geoPosition{Latitude: 45.5, Longitude: 200}
	err := validation.ValidateStruct(&g,
		validation.Field(&g.Latitude, validation.Required, Latitude),
		validation.Field(&g.Longitude, validation.Required, Longitude),
	)
	if assert.NotNil(t, err) {
		assert.Equal(t, "Longitude: must be a valid longitude.", err.Error())
	}

	g2 := geoPosition{Latitude: 45.5, Longitude: 100}
	assert.Nil(t, validation.ValidateStruct(&g2,
		validation.Field(&g2.Latitude, validation.Required, Latitude),
		validation.Field(&g2.Longitude, validation.Required, Longitude),
	))
}

func assertError(t *testing.T, expected string, err error, tag string) {
	if expected == "" {
		assert.Nil(t, err, tag)
	} else if assert.NotNil(t, err, tag) {
		assert.Equal(t, expected, err.Error(), tag)
	}
}

// String coordinates must validate exactly as with govalidator's patterns up to v4.4.1:
// strconv.ParseFloat syntax (exponents, hex, NaN, Inf) is not accepted.
func TestLatitudeLongitude_StringsAsV441(t *testing.T) {
	inputs := []string{
		"0", "-0", "+0", "00", "45", "45.5", "-45.5", "+45.5", "89.999999", "90", "90.0", "90.000", "90.1", "-90", "-90.1",
		"179.9", "180", "180.0", "180.1", "-180", "181", "1000",
		"NaN", "nan", "Inf", "+Inf", "-Inf", "infinity", "1e1", "1E1", "4.5e1", "0x1p-2", "0x10",
		"45.", ".5", "-.5", " 45", "45 ", "4_5", "45,5", "--45", "abc",
	}
	for _, s := range inputs {
		assert.Equal(t, govalidator.IsLatitude(s), Latitude.Validate(s) == nil, "Latitude %q", s)
		assert.Equal(t, govalidator.IsLongitude(s), Longitude.Validate(s) == nil, "Longitude %q", s)
		assert.Equal(t, govalidator.IsLatitude(s), Latitude.Validate([]byte(s)) == nil, "Latitude []byte %q", s)
	}
}

func TestLatitudeLongitude_NonFinite(t *testing.T) {
	for _, v := range []interface{}{math.NaN(), math.Inf(1), math.Inf(-1), float32(math.NaN()), float32(math.Inf(1))} {
		assert.EqualError(t, Latitude.Validate(v), "must be a valid latitude", "Latitude %v", v)
		assert.EqualError(t, Longitude.Validate(v), "must be a valid longitude", "Longitude %v", v)
	}
}

func TestLatitudeLongitude_CustomErrorKeepsNumbers(t *testing.T) {
	r := Latitude.Error("bad lat")
	assert.NoError(t, r.Validate(45.5))
	assert.EqualError(t, r.Validate(91.0), "bad lat")
	assert.EqualError(t, r.Validate("NaN"), "bad lat")

	type degrees float64
	assert.NoError(t, Longitude.Validate(degrees(-122.4)), "named float type")
	assert.EqualError(t, Longitude.Validate(degrees(181)), "must be a valid longitude", "named float type")
}

// A port is in 0-65535. govalidator's URL rules and reOrigin only checked that a port has one
// to five digits, so 65536 and 99999 were accepted (#247).
func TestURLPortRange(t *testing.T) {
	tests := []struct {
		tag   string
		rule  validation.Rule
		value string
		err   string
	}{
		{"URL_max_port", URL, "http://example.com:65535", ""},
		{"URL_port_above_max", URL, "http://example.com:65536", "must be a valid URL"},
		{"URL_port_99999", URL, "http://example.com:99999", "must be a valid URL"},
		{"URL_port_above_max_path", URL, "http://example.com:65536/path", "must be a valid URL"},
		{"URL_port_above_max_query", URL, "https://example.com:65536?q=1", "must be a valid URL"},
		{"URL_zero_port", URL, "http://example.com:0", ""},
		{"URL_port_without_scheme_max", URL, "example.com:65535", ""},
		{"URL_port_without_scheme_above_max", URL, "example.com:65536", "must be a valid URL"},
		{"URL_ipv6_max_port", URL, "http://[::1]:65535", ""},
		{"URL_ipv6_port_above_max", URL, "http://[::1]:65536", "must be a valid URL"},
		{"URL_userinfo_without_port", URL, "http://user:pass@example.com", ""},
		{"URL_userinfo_port_above_max", URL, "http://user:pass@example.com:65536", "must be a valid URL"},
		{"RequestURL_max_port", RequestURL, "http://example.com:65535", ""},
		{"RequestURL_port_above_max", RequestURL, "http://example.com:65536", "must be a valid request URL"},
		{"RequestURL_port_99999", RequestURL, "http://example.com:99999", "must be a valid request URL"},
		{"RequestURL_opaque_digits", RequestURL, "urn:123456", ""},
		{"Origin_max_port", Origin, "https://example.com:65535", ""},
		{"Origin_port_above_max", Origin, "https://example.com:65536", "must be a valid origin"},
	}
	for _, test := range tests {
		err := test.rule.Validate(test.value)
		assertError(t, test.err, err, test.tag)
	}
}

// Through the rules a value has already been parsed by govalidator or matched by reOrigin;
// the helper itself treats an unparsable URL as having no valid port.
func TestHasValidPort(t *testing.T) {
	assert.True(t, hasValidPort("http://example.com:80"))
	assert.True(t, hasValidPort("http://example.com"))
	assert.False(t, hasValidPort("http://example.com:65536"))
	assert.False(t, hasValidPort("http://[::1"))
}

// An origin host may be an IP literal: IPv6 literals are bracketed
// (http://[::1]:3000), and a dotted numeric host is an IPv4 address, so
// 999.999.999.999 is not a valid origin even though its labels match.
func TestOriginIPLiteral(t *testing.T) {
	tests := []struct {
		tag   string
		value string
		err   string
	}{
		{"Origin_ipv6_loopback", "http://[::1]", ""},
		{"Origin_ipv6_port", "http://[::1]:3000", ""},
		{"Origin_ipv6_global", "https://[2001:db8::1]:8443", ""},
		{"Origin_ipv6_uppercase", "https://[2001:DB8::1]", ""},
		{"Origin_ipv4_mapped_ipv6", "http://[::ffff:127.0.0.1]:8080", ""},
		{"Origin_ipv6_port_above_max", "http://[::1]:65536", "must be a valid origin"},
		{"Origin_ipv6_bad_group", "http://[12345::]", "must be a valid origin"},
		{"Origin_ipv6_bad_embedded_ipv4", "http://[::ffff:999.1.1.1]", "must be a valid origin"},
		{"Origin_ipv6_future_literal", "http://[v1.fe]", "must be a valid origin"},
		{"Origin_ipv6_unbracketed", "http://::1", "must be a valid origin"},
		{"Origin_ipv4", "https://127.0.0.1:8080", ""},
		{"Origin_ipv4_octet_above_max", "http://999.999.999.999", "must be a valid origin"},
		{"Origin_ipv4_first_octet_above_max", "http://256.1.1.1", "must be a valid origin"},
		{"Origin_ipv4_five_parts", "http://1.2.3.4.5", "must be a valid origin"},
		{"Origin_ipv4_three_parts", "http://1.2.3", "must be a valid origin"},
	}
	for _, test := range tests {
		err := Origin.Validate(test.value)
		assertError(t, test.err, err, test.tag)
	}
}
