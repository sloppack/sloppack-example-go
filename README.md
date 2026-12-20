# Demo · Night Express

[![Download on sloppack](https://sloppack.github.io/badge.svg)](https://sloppack.github.io/apps/sloppack/sloppack-example-go/)

A tunnel drawn with nested frames. A small interactive go example in the [sloppack](https://sloppack.github.io/) art series.

[Open the artwork](https://sloppack.github.io/sloppack-example-go/) · Move **Perspective** and save a standalone SVG print.

![Night Express preview](preview.png)

## Build locally

Use Go 1.22 or newer to build, then serve the output with Python or any static web server.

```sh
go run . && cp style.css art.js save.js dist/
python3 -m http.server --directory dist 8080
```

Open http://localhost:8080/. The native generator produces the SVG geometry at build time. Plain JavaScript handles the slider in the browser.

The Pages workflow deploys the static build on pushes to main. This is a web example. To package it for Linux, follow the [publisher guide](https://sloppack.github.io/AGENTS.md).

## Local smoke test

Install the test dependency and Chromium once, then run the same build and browser check used for this example:

```sh
python3 -m pip install -r requirements-test.txt
python3 -m playwright install chromium
make test
```

The SVG export is saved directly to your Downloads folder in the desktop Flatpak.
