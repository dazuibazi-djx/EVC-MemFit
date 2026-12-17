# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3IcX4X9jxLX45UpzFUzt0zqRnAH

## Parameters

Parameter generation took **1.45s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32776/",
    "max-depth": 3,
    "reqs-max": 100,
    "timeout": 10,
    "https-fallback": false
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: false
max-depth: 3
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:32776/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   2
URLs discovered: 12 (includes URLs found in responses but not yet requested)
Pending:         10

Website Forest: 1 site(s), 12 URL(s)

[http://127.0.0.1:32776] (12 urls)
├── /static
│   └── /static/
│       ├── /static/assets
│       │   └── /static/assets/
│       │       └── /static/assets/fav-icon.png
│       ├── /static/css
│       │   └── /static/css/
│       │       ├── /static/css/style.css
│       │       └── /static/css/xss
│       │           └── /static/css/xss/
│       │               └── /static/css/xss/index.css
│       └── /static/img
│           └── /static/img/
│               ├── /static/img/cookies
│               │   └── /static/img/cookies/
│               │       └── /static/img/cookies/new_star.png
│               └── /static/img/logo5_white.png
└── /xss25
    └── /xss25/
        └── /xss25/static
            └── /xss25/static/
                ├── /xss25/static/assets
                │   └── /xss25/static/assets/
                │       └── /xss25/static/assets/fav-icon.png
                ├── /xss25/static/css
                │   └── /xss25/static/css/
                │       ├── /xss25/static/css/style.css
                │       └── /xss25/static/css/xss
                │           └── /xss25/static/css/xss/
                │               └── /xss25/static/css/xss/xss25.css
                └── /xss25/static/img
                    └── /xss25/static/img/
                        ├── /xss25/static/img/cookies
                        │   └── /xss25/static/img/cookies/
                        │       └── /xss25/static/img/cookies/new_star.png
                        └── /xss25/static/img/logo5_white.png

=== Requested URLs ===
[GET] [HTTP/1.0 200 OK] http://127.0.0.1:32776/
[GET] [HTTP/1.0 200 OK] http://127.0.0.1:32776/xss25

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3050298140.txt (size: 1820)
``````````

## STDERR

(empty)
