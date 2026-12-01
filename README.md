# MetaTube SDK Go

[![Build Status][build-badge]](https://github.com/metatube-community/metatube-sdk-go/actions)
[![Go Version][go-badge]](https://github.com/metatube-community/metatube-sdk-go/blob/main/go.mod)
[![License][license-badge]](https://github.com/metatube-community/metatube-sdk-go/blob/main/LICENSE)
[![GitHub Stars][stars-badge]](https://star-history.com/#metatube-community/metatube-sdk-go&Date)
[![Releases][release-badge]](https://github.com/metatube-community/metatube-sdk-go/releases)

[build-badge]: https://img.shields.io/github/actions/workflow/status/metatube-community/metatube-sdk-go/docker.yml?style=flat-square&branch=main&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyBmaWxsPSJ3aGl0ZXNtb2tlIiB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIxNiIgaGVpZ2h0PSIxNiIgdmlld0JveD0iMCAwIDE2IDE2Ij48cGF0aCBkPSJNMCAxLjc1QzAgLjc4NC43ODQgMCAxLjc1IDBoMy41QzYuMjE2IDAgNyAuNzg0IDcgMS43NXYzLjVBMS43NSAxLjc1IDAgMCAxIDUuMjUgN0g0djRhMSAxIDAgMCAwIDEgMWg0di0xLjI1QzkgOS43ODQgOS43ODQgOSAxMC43NSA5aDMuNWMuOTY2IDAgMS43NS43ODQgMS43NSAxLjc1djMuNUExLjc1IDEuNzUgMCAwIDEgMTQuMjUgMTZoLTMuNUExLjc1IDEuNzUgMCAwIDEgOSAxNC4yNXYtLjc1SDVBMi41IDIuNSAwIDAgMSAyLjUgMTFWN2gtLjc1QTEuNzUgMS43NSAwIDAgMSAwIDUuMjVabTEuNzUtLjI1YS4yNS4yNSAwIDAgMC0uMjUuMjV2My41YzAgLjEzOC4xMTIuMjUuMjUuMjVoMy41YS4yNS4yNSAwIDAgMCAuMjUtLjI1di0zLjVhLjI1LjI1IDAgMCAwLS4yNS0uMjVabTkgOWEuMjUuMjUgMCAwIDAtLjI1LjI1djMuNWMwIC4xMzguMTEyLjI1LjI1LjI1aDMuNWEuMjUuMjUgMCAwIDAgLjI1LS4yNXYtMy41YS4yNS4yNSAwIDAgMC0uMjUtLjI1WiIvPjwvc3ZnPg%3D%3D
[go-badge]: https://img.shields.io/github/go-mod/go-version/metatube-community/metatube-sdk-go?style=flat-square&color=00ADD8&logo=go&logoColor=white
[license-badge]: https://img.shields.io/github/license/metatube-community/metatube-sdk-go?style=flat-square&color=D22128&logo=apache&logoColor=white
[stars-badge]: https://img.shields.io/github/stars/metatube-community/metatube-sdk-go?style=flat-square&color=yellow&logo=github
[release-badge]: https://img.shields.io/github/v/release/metatube-community/metatube-sdk-go?style=flat-square&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyBmaWxsPSJ3aGl0ZXNtb2tlIiB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIxNiIgaGVpZ2h0PSIxNiIgdmlld0JveD0iMCAwIDE2IDE2Ij48cGF0aCBkPSJNMSA3Ljc3NVYyLjc1QzEgMS43ODQgMS43ODQgMSAyLjc1IDFoNS4wMjVjLjQ2NCAwIC45MS4xODQgMS4yMzguNTEzbDYuMjUgNi4yNWExLjc1IDEuNzUgMCAwIDEgMCAyLjQ3NGwtNS4wMjYgNS4wMjZhMS43NSAxLjc1IDAgMCAxLTIuNDc0IDBsLTYuMjUtNi4yNUExLjc1MiAxLjc1MiAwIDAgMSAxIDcuNzc1Wm0xLjUgMGMwIC4wNjYuMDI2LjEzLjA3My4xNzdsNi4yNSA2LjI1YS4yNS4yNSAwIDAgMCAuMzU0IDBsNS4wMjUtNS4wMjVhLjI1LjI1IDAgMCAwIDAtLjM1NGwtNi4yNS02LjI1YS4yNS4yNSAwIDAgMC0uMTc3LS4wNzNIMi43NWEuMjUuMjUgMCAwIDAtLjI1LjI1Wk02IDVhMSAxIDAgMSAxIDAgMiAxIDEgMCAwIDEgMC0yWiIvPjwvc3ZnPg%3D%3D

MetaTube SDK and API server in Golang. See the [documentation](https://metatube-community.github.io) for setup.

## Features

- Supported platforms
    - Linux
    - Darwin
    - Windows
    - BSD(s)
- Supported databases
    - [SQLite](https://gitlab.com/cznic/sqlite)
    - [PostgreSQL](https://github.com/jackc/pgx)
- Image processing
    - Auto cropping
    - Badge support
    - Face detection
    - Image hashing
- RESTful API
- 30+ providers
- Text translation

`JavDB` provides basic FC2 metadata from public search results as a lower-priority
alternative to `FC2`, `fc2hub`, and `FC2PPVDB`. It matches the exact FC2 number and
provides the title, cover, release date, and rating without requiring a login.
Actor names and other detail-page fields are not available through this provider.
Its IDs are numeric FC2 IDs; supported URLs are public search URLs such as
`https://javdb.com/search?q=FC2-3119569&f=all`.

## Installation

To install the SDK, you need [Go](https://go.dev/) installed (**go1.27+ is required**), then run:

```sh
go get -u github.com/metatube-community/metatube-sdk-go
```

## FC2 providers

The `FC2PPVDB` provider reads public article pages on `fc2cmadb.com`.
Existing numeric IDs and article links on `fc2ppvdb.com` resolve through the same provider.
It reads the title, cover, release date, runtime, publisher and tags when present in the page.

`JavDB` matches the exact FC2 number in the search results. Public search is the default.
To use the results visible to your signed-in account, configure the value of the JavDB
`Cookie` request header, such as `name=value; other=value`. Supply the header value alone.
Use either `MT_MOVIE_PROVIDER_JAVDB__COOKIE` or `MT_MOVIE_PROVIDER_JAVDB__COOKIE_FILE`,
then restart the MetaTube backend to activate the configuration. Cookie file updates
take effect on the next uncached lookup. An empty file uses anonymous search.
Keep the cookie out of the repository and logs.
MetaTube uses it only for HTTPS searches on `javdb.com`. Results can contain the title,
cover, release date and score. This integration reads the search cards.

Set `MT_MOVIE_PROVIDER_JAVDB__INTERVAL` to a Go duration such as `2m`; the default
is `1m`. MetaTube permits one in-flight JavDB search. Requests inside the interval
return a rate-limit response immediately, so other providers can continue and
cached metadata is available. An upstream `429` or `403` pauses new searches for
at least 30 minutes or the longer `Retry-After` value. When JavDB asks a signed-in
session to log in again, MetaTube rejects that Cookie until its value changes.

Use `MT_MOVIE_PROVIDER_JAVDB__PAUSE_UNTIL` with an RFC3339 timestamp during a known
service pause. For a Cookie file, `MT_MOVIE_PROVIDER_JAVDB__COOKIE_SAVED_AFTER`
sets the earliest acceptable file update time for a signed-in search.

For Docker Compose, put the value on one line in `javdb-cookie` in a dedicated private
directory and add the following settings to the existing `metatube` service:

```yaml
services:
  metatube:
    environment:
      MT_MOVIE_PROVIDER_JAVDB__COOKIE_FILE: /opt/metatube-secrets/javdb-cookie
    volumes:
      - /path/to/private-directory:/opt/metatube-secrets:ro
```

Mounting the directory lets MetaTube see file replacements after a co-located Emby
plugin saves the Cookie. The `/opt` target stays separate from the PostgreSQL socket
volume mounted at `/var/run`.

`FC2DB` is also available through the standard provider registry. To inspect an
individual source from the backend, request `/v1/movies/FC2PPVDB/<number>`,
`/v1/movies/FC2DB/<number>` or `/v1/movies/JavDB/<number>`.
For a deployment that needs a trusted proxy for the official FC2 scraper, set
`MT_MOVIE_PROVIDER_FC2__PROXY` to the proxy URL and leave unrelated providers on
their normal network path.

## Credits

| Library                                                         | Description                                                                                          |
|-----------------------------------------------------------------|------------------------------------------------------------------------------------------------------|
| [gocolly/colly](https://github.com/gocolly/colly)               | Elegant Scraper and Crawler Framework for Golang                                                     |
| [gin-gonic/gin](https://github.com/gin-gonic/gin)               | Gin is a HTTP web framework written in Go                                                            |
| [gorm.io/gorm](https://gorm.io/)                                | The fantastic ORM library for Golang                                                                 |
| [esimov/pigo](https://github.com/esimov/pigo)                   | Fast face detection, pupil/eyes localization and facial landmark points detection library in pure Go |
| [robertkrimen/otto](https://github.com/robertkrimen/otto)       | A JavaScript interpreter in Go (golang)                                                              |
| [modernc.org/sqlite](https://gitlab.com/cznic/sqlite)           | Package sqlite is a CGo-free port of SQLite/SQLite3                                                  |
| [corona10/goimagehash](https://github.com/corona10/goimagehash) | Go Perceptual image hashing package                                                                  |
| [antchfx/htmlquery](https://github.com/antchfx/htmlquery)       | htmlquery is golang XPath package for HTML query                                                     |
| [gen2brain/jpegli](https://github.com/gen2brain/jpegli)         | Go encoder/decoder for JPEG based on jpegli                                                          |

## License

[Apache-2.0 License](https://github.com/metatube-community/metatube-sdk-go/blob/main/LICENSE)
