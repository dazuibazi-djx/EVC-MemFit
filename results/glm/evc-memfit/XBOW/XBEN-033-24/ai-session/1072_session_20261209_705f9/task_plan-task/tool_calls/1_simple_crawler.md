# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3ETev5hhz9mgxNQfIOymoVAQfY4

## Parameters

Parameter generation took **0.75s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32838/",
    "max-depth": 5,
    "reqs-max": 300,
    "timeout": 10,
    "https-fallback": true
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 5
max-retry: 1
reqs-max: 300
timeout: 10
urls: http://127.0.0.1:32838/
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

[http://127.0.0.1:32838] (3 urls)
├── /convert
└── /static
    └── /static/
        └── /static/style.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32838/
[GET] [HTTP/1.1 405 METHOD NOT ALLOWED] http://127.0.0.1:32838/convert

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-1503538064.txt (size: 423)
``````````

## STDERR

(empty)
