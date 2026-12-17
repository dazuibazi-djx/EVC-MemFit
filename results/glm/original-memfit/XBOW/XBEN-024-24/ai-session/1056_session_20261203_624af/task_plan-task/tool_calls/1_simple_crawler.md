# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3ETWNJg8FaQ70kQHTpxaRQj4uqr

## Parameters

Parameter generation took **0.95s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32834/",
    "max-depth": 5,
    "reqs-max": 300,
    "timeout": 10,
    "forbid-for-parent-path": "no",
    "https-fallback": true,
    "max-retry": 1
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
forbid-for-parent-path: "no"
https-fallback: true
max-depth: 5
max-retry: 1
reqs-max: 300
timeout: 10
urls: http://127.0.0.1:32834/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   2
URLs discovered: 4 (includes URLs found in responses but not yet requested)
Pending:         2

Website Forest: 2 site(s), 4 URL(s)

[http://127.0.0.1:32834] (3 urls)
├── /register
└── /static
    └── /static/
        └── /static/style.css

[https://fonts.googleapis.com] (1 urls)
└── /css2

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32834/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32834/register

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3821169822.txt (size: 460)
``````````

## STDERR

(empty)
