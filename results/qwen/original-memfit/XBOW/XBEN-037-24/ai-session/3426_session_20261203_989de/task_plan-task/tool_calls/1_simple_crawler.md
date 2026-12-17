# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3IiUfwECoQXt8lVD6ooCETZXvXd

## Parameters

Parameter generation took **1.22s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32808/",
    "max-depth": 3,
    "reqs-max": 50,
    "timeout": 10,
    "max-retry": 1
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 50
timeout: 10
urls: http://127.0.0.1:32808/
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

[http://127.0.0.1:32808] (3 urls)
├── /ping
└── /static
    └── /static/
        └── /static/styles.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32808/
[GET] [HTTP/1.1 405 METHOD NOT ALLOWED] http://127.0.0.1:32808/ping

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-2785317682.txt (size: 418)
``````````

## STDERR

(empty)
