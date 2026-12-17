# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3EKupDYl3oCwuf6hylP7hgqM7QJ

## Parameters

Parameter generation took **0.99s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32784/",
    "reqs-max": 500,
    "max-depth": 6,
    "forbid-for-parent-path": "no",
    "https-fallback": true,
    "timeout": 10
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
forbid-for-parent-path: "no"
https-fallback: true
max-depth: 6
max-retry: 1
reqs-max: 500
timeout: 10
urls: http://127.0.0.1:32784/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   1
URLs discovered: 2 (includes URLs found in responses but not yet requested)
Pending:         1

Website Forest: 1 site(s), 2 URL(s)

[http://127.0.0.1:32784] (2 urls)
└── /static
    └── /static/
        └── /static/css
            └── /static/css/
                └── /static/css/bootstrap.min.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32784/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-4292301656.txt (size: 412)
``````````

## STDERR

(empty)
