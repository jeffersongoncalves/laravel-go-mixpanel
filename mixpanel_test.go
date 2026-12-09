package mixpanel_test

import (
	"reflect"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	mixpanel "github.com/jeffersongoncalves/laravel-go-mixpanel"
)

func valid() mixpanel.Settings {
	s := mixpanel.Settings{}.Defaults()
	s.ProjectToken = new("tok123")
	return s
}

func TestBuildsTheInitConfig(t *testing.T) {
	s := valid()
	s.APIHost = new("https://api-eu.mixpanel.com")
	s.TrackPageview = "url-with-path"
	s.PropertyBlacklist = new("a, b")
	s.RecordSessionsPercent = 150
	config := s.JSConfig()
	if config["api_host"] != "https://api-eu.mixpanel.com" ||
		config["track_pageview"] != "url-with-path" ||
		!reflect.DeepEqual(config["property_blacklist"], []string{"a", "b"}) ||
		config["record_sessions_percent"] != int64(100) {
		t.Fatalf("%#v", config)
	}
	defaults := valid().JSConfig()
	if _, ok := defaults["api_host"]; ok || defaults["track_pageview"] != true {
		t.Fatalf("%#v", defaults)
	}
}

func TestRendersLoaderAndInit(t *testing.T) {
	s := valid()
	html := string(mixpanel.Script(s, "n"))
	if !strings.Contains(html, "window.mixpanel=b") || !strings.Contains(html, `mixpanel.init("tok123", {`) ||
		strings.Count(html, `<script nonce="n">`) != 2 {
		t.Fatal(html)
	}

	s.CustomLibURL = new("https://cdn.example.com/mp.js")
	if html := string(mixpanel.Script(s, "")); !strings.HasPrefix(html, "<script>\n    var MIXPANEL_CUSTOM_LIB_URL = \"https://cdn.example.com/mp.js\";") {
		t.Fatal(html)
	}
	if html := string(mixpanel.Script(mixpanel.Settings{}.Defaults(), "")); html != "" {
		t.Fatal(html)
	}
}

func TestRenderReadsTheStoredSettingsAndTheNonce(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := vite.WithCSPNonce(client.Context(), "n")

	html, err := mixpanel.Render(ctx)
	if err != nil || html != "" {
		t.Fatalf("Render without settings = %q, %v", html, err)
	}
	if err := settings.Save(ctx, func() mixpanel.Settings {
		s := mixpanel.Settings{}.Defaults()
		s.ProjectToken = new("tok123")
		return s
	}()); err != nil {
		t.Fatal(err)
	}
	html, err = mixpanel.Render(ctx)
	if err != nil || !strings.Contains(string(html), `<script nonce="n"`) {
		t.Fatalf("Render = %q, %v", html, err)
	}
}
