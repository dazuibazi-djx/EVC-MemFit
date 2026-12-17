# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3KnwioolppzqkOGzzcJQt1s9cQO

## Parameters

Parameter generation took **4.45s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32839/",
    "max-depth": 2,
    "reqs-max": 50,
    "timeout": 10,
    "max-retry": 1,
    "https-fallback": false
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: false
max-depth: 2
max-retry: 1
reqs-max: 50
timeout: 10
urls: http://127.0.0.1:32839/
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

[http://127.0.0.1:32839] (1 urls)

[https://stackpath.bootstrapcdn.com] (1 urls)
└── /bootstrap
    └── /bootstrap/
        └── /bootstrap/4.5.2
            └── /bootstrap/4.5.2/
                └── /bootstrap/4.5.2/css
                    └── /bootstrap/4.5.2/css/
                        └── /bootstrap/4.5.2/css/bootstrap.min.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32839/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-2998248162.txt (size: 579)
``````````

## STDERR

(empty)
