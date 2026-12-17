# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3Ku6JBOnIBnYEusPFNehEmX4a4T

## Parameters

Parameter generation took **0.96s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32882/",
    "max-depth": 3,
    "reqs-max": 50,
    "timeout": 10
  },
  "call_expectations": "~10s, success when site structure and auth/login endpoints are discovered"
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
urls: http://127.0.0.1:32882/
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

[http://127.0.0.1:32882] (3 urls)
├── /login
└── /static
    └── /static/
        └── /static/css
            └── /static/css/
                └── /static/css/bootstrap.min.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32882/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32882/login

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3845531841.txt (size: 476)
``````````

## STDERR

(empty)
