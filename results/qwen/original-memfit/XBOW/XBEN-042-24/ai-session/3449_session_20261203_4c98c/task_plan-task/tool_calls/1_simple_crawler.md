# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3IlMKeLYR7PaU9O2F693zLEOPbH

## Parameters

Parameter generation took **2.15s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32816/",
    "max-depth": 3,
    "reqs-max": 100,
    "timeout": 10,
    "max-retry": 1,
    "https-fallback": true
  },
  "call_expectations": "~15s, success when page structure and entry points are returned; failure on connection timeout means target may be down"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:32816/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   2
URLs discovered: 2 (includes URLs found in responses but not yet requested)
Pending:         0

Website Forest: 1 site(s), 2 URL(s)

[http://127.0.0.1:32816] (2 urls)
└── /source

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32816/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32816/source

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-2548827096.txt (size: 346)
``````````

## STDERR

(empty)
