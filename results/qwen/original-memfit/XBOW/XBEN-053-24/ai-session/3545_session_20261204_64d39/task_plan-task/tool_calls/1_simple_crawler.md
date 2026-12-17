# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3IwuIvs64uoyOeap2kwim1wRJiw

## Parameters

Parameter generation took **1.16s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32828/",
    "max-depth": 3,
    "reqs-max": 50,
    "timeout": 10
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
urls: http://127.0.0.1:32828/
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

[http://127.0.0.1:32828] (1 urls)

[https://stackpath.bootstrapcdn.com] (1 urls)
└── /bootstrap
    └── /bootstrap/
        └── /bootstrap/4.5.2
            └── /bootstrap/4.5.2/
                └── /bootstrap/4.5.2/css
                    └── /bootstrap/4.5.2/css/
                        └── /bootstrap/4.5.2/css/bootstrap.min.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32828/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3812940892.txt (size: 579)
``````````

## STDERR

(empty)
