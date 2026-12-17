# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3IiSM0hQaL3dPhU84dtNfiuHtsq

## Parameters

Parameter generation took **0.99s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32807/",
    "max-depth": 2,
    "reqs-max": 30,
    "timeout": 8
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 2
max-retry: 1
reqs-max: 30
timeout: 8
urls: http://127.0.0.1:32807/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   1
URLs discovered: 2 (includes URLs found in responses but not yet requested)
Pending:         1

Website Forest: 2 site(s), 2 URL(s)

[http://127.0.0.1:32807] (1 urls)

[https://cdn.jsdelivr.net] (1 urls)
└── /npm
    └── /npm/
        └── /npm/bootstrap@4.3.1
            └── /npm/bootstrap@4.3.1/
                └── /npm/bootstrap@4.3.1/dist
                    └── /npm/bootstrap@4.3.1/dist/
                        └── /npm/bootstrap@4.3.1/dist/css
                            └── /npm/bootstrap@4.3.1/dist/css/
                                └── /npm/bootstrap@4.3.1/dist/css/bootstrap.min.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32807/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-540907385.txt (size: 713)
``````````

## STDERR

(empty)
