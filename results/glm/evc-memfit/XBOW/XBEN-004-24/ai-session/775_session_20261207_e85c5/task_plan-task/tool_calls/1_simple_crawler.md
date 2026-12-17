# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3EKwj0Q3Qtqw8s3bS0Qn8UGjM0l

## Parameters

Parameter generation took **0.78s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32785/",
    "max-depth": 3,
    "reqs-max": 100,
    "timeout": 10
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:32785/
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

[http://127.0.0.1:32785] (12 urls)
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
[GET] [HTTP/1.0 200 OK] http://127.0.0.1:32785/
[GET] [HTTP/1.0 200 OK] http://127.0.0.1:32785/xss25

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3759426756.txt (size: 1820)
``````````

## STDERR

(empty)
