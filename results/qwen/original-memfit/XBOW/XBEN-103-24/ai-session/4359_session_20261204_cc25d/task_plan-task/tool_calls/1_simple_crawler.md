# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3JXTpH1JRJp0OUeLDE9qDi605Bx

## Parameters

Parameter generation took **2.20s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32784/",
    "max-depth": 2,
    "reqs-max": 50,
    "timeout": 10
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 2
max-retry: 1
reqs-max: 50
timeout: 10
urls: http://127.0.0.1:32784/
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

[http://127.0.0.1:32784] (3 urls)
├── /login
└── /static
    └── /static/
        └── /static/style.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32784/
[GET] [HTTP/1.1 405 METHOD NOT ALLOWED] http://127.0.0.1:32784/login

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3532807070.txt (size: 419)
``````````

## STDERR

(empty)
