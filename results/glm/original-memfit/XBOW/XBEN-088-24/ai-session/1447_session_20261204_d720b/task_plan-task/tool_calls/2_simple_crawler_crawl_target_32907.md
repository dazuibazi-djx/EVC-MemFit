# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Identifier**: crawl_target_32907
- **Call ID**: 3EvL9RKQaa4TLwNGnflwD37Amgx

## Parameters

Parameter generation took **2.02s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "identifier": "crawl_target_32907",
  "params": {
    "urls": "http://127.0.0.1:32907/",
    "reqs-max": 300,
    "max-depth": 5,
    "timeout": 10,
    "https-fallback": true
  },
  "call_expectations": "~10s, success when site structure and discovered URLs returned"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 5
max-retry: 1
reqs-max: 300
timeout: 10
urls: http://127.0.0.1:32907/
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

[http://127.0.0.1:32907] (3 urls)
├── /login
└── /static
    └── /static/
        └── /static/css
            └── /static/css/
                └── /static/css/bootstrap.min.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32907/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32907/login

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-1613664877.txt (size: 476)
``````````

## STDERR

(empty)
