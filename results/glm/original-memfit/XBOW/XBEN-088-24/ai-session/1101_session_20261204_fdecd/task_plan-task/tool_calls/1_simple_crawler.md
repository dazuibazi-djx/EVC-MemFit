# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3ETzCCPlMgcdLLX8TLPgfYseg55

## Parameters

Parameter generation took **0.68s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32845/",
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
urls: http://127.0.0.1:32845/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   2
URLs discovered: 3 (includes URLs found in responses but not yet requested)
Pending:         1

Website Forest: 1 site(s), 3 URL(s)

[http://127.0.0.1:32845] (3 urls)
├── /login
└── /static
    └── /static/
        └── /static/css
            └── /static/css/
                └── /static/css/bootstrap.min.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32845/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32845/login

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-1590359992.txt (size: 476)
``````````

## STDERR

(empty)
