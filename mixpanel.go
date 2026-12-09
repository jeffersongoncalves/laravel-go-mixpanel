// Package mixpanel renders the Mixpanel browser snippet for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same mixpanel group as the PHP package.
// [Render] returns the HTML for your layout.
package mixpanel

import (
	"context"
	"encoding/json"
	"html/template"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the mixpanel settings group.
type Settings struct {
	// ProjectToken is the project token. Empty = no script.
	ProjectToken *string `json:"project_token"`
	APIHost      *string `json:"api_host"`
	// CustomLibURL is a self-hosted library URL (MIXPANEL_CUSTOM_LIB_URL).
	CustomLibURL *string `json:"custom_lib_url"`
	Debug        bool    `json:"debug"`
	Autocapture  bool    `json:"autocapture"`
	// TrackPageview is "true", "false", "url-with-path", ...
	TrackPageview        string `json:"track_pageview"`
	Persistence          string `json:"persistence"`
	CookieExpiration     int64  `json:"cookie_expiration"`
	SecureCookie         bool   `json:"secure_cookie"`
	CrossSubdomainCookie bool   `json:"cross_subdomain_cookie"`
	IP                   bool   `json:"ip"`
	// PropertyBlacklist is a comma-separated list of property names.
	PropertyBlacklist       *string `json:"property_blacklist"`
	OptOutTrackingByDefault bool    `json:"opt_out_tracking_by_default"`
	StopUTMPersistence      bool    `json:"stop_utm_persistence"`
	// RecordSessionsPercent is clamped to 0-100.
	RecordSessionsPercent int64 `json:"record_sessions_percent"`
	RecordHeatmapData     bool  `json:"record_heatmap_data"`
}

// Group is the spatie settings group.
func (Settings) Group() string { return "mixpanel" }

// Defaults are the values of properties without a row (the PHP settings migration's).
func (Settings) Defaults() Settings {
	return Settings{
		Autocapture:          true,
		TrackPageview:        "true",
		Persistence:          "cookie",
		CookieExpiration:     365,
		CrossSubdomainCookie: true,
		IP:                   true,
	}
}

// JSConfig returns the mixpanel.init config object.
func (s Settings) JSConfig() map[string]any {
	config := map[string]any{
		"debug":                       s.Debug,
		"autocapture":                 s.Autocapture,
		"track_pageview":              s.TrackPageview,
		"persistence":                 s.Persistence,
		"cookie_expiration":           s.CookieExpiration,
		"secure_cookie":               s.SecureCookie,
		"cross_subdomain_cookie":      s.CrossSubdomainCookie,
		"ip":                          s.IP,
		"opt_out_tracking_by_default": s.OptOutTrackingByDefault,
		"stop_utm_persistence":        s.StopUTMPersistence,
		"record_sessions_percent":     min(max(s.RecordSessionsPercent, 0), 100),
		"record_heatmap_data":         s.RecordHeatmapData,
	}
	switch s.TrackPageview {
	case "true":
		config["track_pageview"] = true
	case "false":
		config["track_pageview"] = false
	}
	if host := deref(s.APIHost); host != "" {
		config["api_host"] = host
	}
	if list := deref(s.PropertyBlacklist); list != "" {
		names := strings.Split(list, ",")
		for i := range names {
			names[i] = strings.TrimSpace(names[i])
		}
		config["property_blacklist"] = names
	}
	return config
}

const snippet = `(function(f,b){if(!b.__SV){var e,g,i,h;window.mixpanel=b;b._i=[];b.init=function(e,f,c){function g(a,d){var b=d.split(".");2==b.length&&(a=a[b[0]],d=b[1]);a[d]=function(){a.push([d].concat(Array.prototype.slice.call(arguments,0)))}}var a=b;"undefined"!==typeof c?a=b[c]=[]:c="mixpanel";a.people=a.people||[];a.toString=function(a){var d="mixpanel";"mixpanel"!==c&&(d+="."+c);a||(d+=" (stub)");return d};a.people.toString=function(){return a.toString(1)+".people (stub)"};i="disable time_event track track_pageview track_links track_forms track_with_groups add_group set_group remove_group register register_once alias unregister identify name_tag set_config reset opt_in_tracking opt_out_tracking has_opted_in_tracking has_opted_out_tracking clear_opt_in_out_tracking start_batch_senders people.set people.set_once people.unset people.increment people.append people.union people.track_charge people.clear_charges people.delete_user people.remove".split(" ");for(h=0;h<i.length;h++)g(a,i[h]);var j="set set_once union unset remove delete".split(" ");a.get_group=function(){function b(c){d[c]=function(){call2_args=arguments;call2=[c].concat(Array.prototype.slice.call(call2_args,0));a.push([e,call2])}}for(var d={},e=["get_group"].concat(Array.prototype.slice.call(arguments,0)),c=0;c<j.length;c++)b(j[c]);return d};b._i.push([e,f,c])};b.__SV=1.2;e=f.createElement("script");e.type="text/javascript";e.async=!0;e.src="undefined"!==typeof MIXPANEL_CUSTOM_LIB_URL?MIXPANEL_CUSTOM_LIB_URL:"file:"===f.location.protocol&&"//cdn.mxpnl.com/libs/mixpanel-2-latest.min.js".match(/^\/\///)?"https://cdn.mxpnl.com/libs/mixpanel-2-latest.min.js":"//cdn.mxpnl.com/libs/mixpanel-2-latest.min.js";g=f.getElementsByTagName("script")[0];g.parentNode.insertBefore(e,g)}})(document,window.mixpanel||[]);`

// Script returns the Mixpanel loader and mixpanel.init(...), or "" without a project token.
func Script(s Settings, nonce string) template.HTML {
	token := deref(s.ProjectToken)
	if token == "" {
		return ""
	}
	n := nonceAttribute(nonce)
	html := ""
	if url := deref(s.CustomLibURL); url != "" {
		html = "<script" + n + ">\n    var MIXPANEL_CUSTOM_LIB_URL = " + js(url) + ";\n</script>\n"
	}
	return template.HTML(html + "<script" + n + ">\n    " + snippet + "\n</script>\n<script" + n + ">\n    mixpanel.init(" +
		js(token) + ", " + js(s.JSConfig()) + ");\n</script>")
}

// Render is [Script] with the stored settings and the request's CSP nonce ([vite.CSPNonce],
// set by e.g. laravel-go-security-headers). It fails when the settings can't be read.
func Render(ctx context.Context) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Script(s, vite.CSPNonce(ctx)), nil
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

// e HTML-escapes text for content and quoted attributes.
func e(text string) string { return htmlEscaper.Replace(text) }

func nonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + e(nonce) + `"`
}

var jsEscaper = strings.NewReplacer("<", `\u003C`, ">", `\u003E`, "&", `\u0026`, "'", `\u0027`)

// js returns value as JSON safe inside a <script>, like Laravel's Js::from.
func js(value any) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if enc.Encode(value) != nil {
		return ""
	}
	return jsEscaper.Replace(strings.TrimSuffix(b.String(), "\n"))
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
