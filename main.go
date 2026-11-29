package ipinfo

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"
)

var geoIPClient = &http.Client{Timeout: 5 * time.Second}

type IP struct {
	Ip            string `json:"ip"`
	City          string `json:"city"`
	Organization  string `json:"organization"`
	Asn           string `json:"asn"`
	Region        string `json:"region"`
	RegionCode    string `json:"region_code"`
	Country       string `json:"country"`
	CountryCode   string `json:"country_code"`
	CountryCode3  string `json:"country_code3"`
	ContinentCode string `json:"continent_code"`
	PostalCode    string `json:"postal_code"`
	Timezone      string `json:"timezone"`
	Latitude      string `json:"latitude"`
	Longitude     string `json:"longitude"`
	IsPrivate     bool   `json:"isPrivate,omitempty"`
	Str           string `json:"str,omitempty"`
}

func ParseIP(ipStr string) IP {
	lookupIP := ipStr
	if ipStr != "" && !slices.Contains([]string{"ipv4", "ipv6"}, ipStr) {
		ip := net.ParseIP(strings.TrimSpace(ipStr))
		if ip == nil {
			return IP{Ip: "not available"}
		}
		if ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
			return IP{
				Ip:        ip.String(),
				IsPrivate: true,
				Str:       fmt.Sprintf("%s - private IP", ip.String()),
			}
		}
		lookupIP = ip.String()
	}

	apiURL := fmt.Sprintf("https://api.seeip.org/geoip/%s", lookupIP)
	if slices.Contains([]string{"ipv4", "ipv6"}, lookupIP) {
		apiURL = fmt.Sprintf("https://%s.seeip.org/geoip/", lookupIP)
	}

	resp, err := geoIPClient.Get(apiURL)
	if err != nil {
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
		return IP{Ip: "not available"}
	}
	if resp == nil || resp.Body == nil {
		return IP{Ip: "not available"}
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return IP{Ip: "not available"}
	}
	data := IP{Ip: lookupIP}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&data); err != nil {
		return IP{Ip: "not available"}
	}
	data.Str = fmt.Sprintf("%s - %s - %s", data.Ip, data.Organization, strings.Join([]string{data.City, data.Region, data.Country}, ", "))
	return data
}

func ParseMyIP() IP {
	return ParseIP("")
}

func ParseMyIPv4() IP {
	return ParseIP("ipv4")
}

func ParseMyIPv6() IP {
	return ParseIP("ipv6")
}

func ClientIP(req *http.Request) string {
	ipHeaders := []string{
		"Cf-Connecting-Ip",
		"Fastly-Client-Ip",
		"X-Appengine-User-Ip",
		"X-Real-Ip",
		"X-Forwarded-For",
	}
	for _, h := range ipHeaders {
		for _, value := range req.Header.Values(h) {
			for _, candidate := range strings.Split(value, ",") {
				if ip := net.ParseIP(strings.TrimSpace(candidate)); ip != nil {
					return ip.String()
				}
			}
		}
	}
	ip, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil {
		ip = req.RemoteAddr
	}
	if parsed := net.ParseIP(strings.TrimSpace(ip)); parsed != nil {
		return parsed.String()
	}
	return "not available"
}

func ParseClientIP(req *http.Request) IP {
	return ParseIP(ClientIP(req))
}
