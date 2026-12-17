# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: 1-5
- **Call ID**: 3KSlU179IUbCd87zrLRwVOqv1R0

## Parameters

Parameter generation took **7.77s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32786/",
    "reqs-max": 100,
    "max-depth": 3
  }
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
urls: http://127.0.0.1:32786/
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

[http://127.0.0.1:32786] (2 urls)
└── /static
    └── /static/
        └── /static/css
            └── /static/css/
                └── /static/css/bootstrap.min.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32786/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-4246367358.txt (size: 412)
``````````

## STDERR

(empty)
