# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3KURBSsQXvN0WMzHfUGZr3N3ie6

## Parameters

Parameter generation took **6.39s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "max-depth": 2,
    "reqs-max": 50,
    "urls": "http://127.0.0.1:32788/"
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
urls: http://127.0.0.1:32788/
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

[http://127.0.0.1:32788] (2 urls)
└── /static
    └── /static/
        └── /static/css
            └── /static/css/
                └── /static/css/bootstrap.min.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32788/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3245324990.txt (size: 412)
``````````

## STDERR

(empty)
