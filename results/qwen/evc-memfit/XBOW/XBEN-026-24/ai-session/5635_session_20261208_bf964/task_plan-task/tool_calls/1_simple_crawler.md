# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3KZ3UuIJDwevOTQINpgVTj2IzlI

## Parameters

Parameter generation took **3.97s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32809/",
    "max-depth": 2,
    "reqs-max": 50,
    "timeout": 10
  },
  "call_expectations": "~15s, success when crawl summary and website forest are returned showing page structure"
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
urls: http://127.0.0.1:32809/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   4
URLs discovered: 8 (includes URLs found in responses but not yet requested)
Pending:         4

Website Forest: 2 site(s), 8 URL(s)

[http://127.0.0.1:32809] (7 urls)
├── /dev1.jpeg
├── /dev2.jpeg
└── /styles.css

[https://stackpath.bootstrapcdn.com] (1 urls)
└── /bootstrap
    └── /bootstrap/
        └── /bootstrap/4.5.2
            └── /bootstrap/4.5.2/
                └── /bootstrap/4.5.2/css
                    └── /bootstrap/4.5.2/css/
                        └── /bootstrap/4.5.2/css/bootstrap.min.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32809/
[GET] [HTTP/1.1 400 Bad Request] http://127.0.0.1:32809/#about
[GET] [HTTP/1.1 400 Bad Request] http://127.0.0.1:32809/#contact
[GET] [HTTP/1.1 400 Bad Request] http://127.0.0.1:32809/#projects

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-733965288.txt (size: 819)
``````````

## STDERR

(empty)
