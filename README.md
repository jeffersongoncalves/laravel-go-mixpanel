![Laravel Go Mixpanel](banners/laravel-go-mixpanel.png)

# Laravel Go Mixpanel

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-mixpanel?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-mixpanel/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-mixpanel/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-mixpanel/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-mixpanel?style=flat-square)](LICENSE.md)

[Mixpanel browser snippet](https://mixpanel.com) for [Laravel for Go](https://laravel.com/go), with its settings stored in the database: change them without a deploy.

Go port of [jeffersongoncalves/laravel-mixpanel](https://github.com/jeffersongoncalves/laravel-mixpanel). The settings live in the same `settings` rows (group `mixpanel`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-mixpanel
```

Add the settings package (it creates the `settings` table):

```go
import settings "github.com/jeffersongoncalves/laravel-go-settings"

laravel.Options{
	Packages: []laravel.Package{settings.New()},
}
```

## Usage

```go
import mixpanel "github.com/jeffersongoncalves/laravel-go-mixpanel"

s := mixpanel.Settings{}.Defaults()
s.ProjectToken = new("abc123")
err := settings.Save(ctx, s)

// in your layout's <head>; "" without a token
html, err := mixpanel.Render(r)
```

`Render` adds the request's CSP nonce (`vite.CSPNonce`, set by [laravel-go-security-headers](https://github.com/jeffersongoncalves/laravel-go-security-headers)). `mixpanel.Script(s, nonce)` renders from given settings. Both return `template.HTML`, ready for `html/template`.

For server-side tracking and the Mixpanel APIs, see [laravel-go-mixpanel-api](https://github.com/jeffersongoncalves/laravel-go-mixpanel-api).

## Settings

| Setting | Default | Meaning |
|---|---|---|
| `project_token` | `nil` | Project token. Empty renders nothing. |
| `api_host` | `nil` | e.g. `https://api-eu.mixpanel.com`. |
| `custom_lib_url` | `nil` | Self-hosted library (`MIXPANEL_CUSTOM_LIB_URL`). |
| `debug` | `false` |  |
| `autocapture` | `true` |  |
| `track_pageview` | `"true"` | `"true"`/`"false"` become booleans, other values pass through (`url-with-path`). |
| `persistence` | `"cookie"` | `cookie` or `localStorage`. |
| `cookie_expiration` | `365` | Days. |
| `secure_cookie` | `false` |  |
| `cross_subdomain_cookie` | `true` |  |
| `ip` | `true` |  |
| `property_blacklist` | `nil` | Comma-separated property names. |
| `opt_out_tracking_by_default` | `false` |  |
| `stop_utm_persistence` | `false` |  |
| `record_sessions_percent` | `0` | Session replay sampling, clamped to 0-100. |
| `record_heatmap_data` | `false` |  |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

`Render` fails when the settings can't be read (the PHP package renders nothing instead).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
