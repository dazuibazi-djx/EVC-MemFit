# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3IetsHGK1U3FLj6GN8o7uugqhuJ

## Parameters

Parameter generation took **1.46s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32791/",
    "max-depth": 3,
    "reqs-max": 50,
    "timeout": 10,
    "max-retry": 1,
    "forbid-for-parent-path": "no",
    "https-fallback": true
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
forbid-for-parent-path: "no"
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 50
timeout: 10
urls: http://127.0.0.1:32791/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   2
URLs discovered: 3 (includes URLs found in responses but not yet requested)
Pending:         1

Website Forest: 2 site(s), 3 URL(s)

[http://127.0.0.1:32791] (2 urls)
└── /token

[https://stackpath.bootstrapcdn.com] (1 urls)
└── /bootstrap
    └── /bootstrap/
        └── /bootstrap/4.5.2
            └── /bootstrap/4.5.2/
                └── /bootstrap/4.5.2/css
                    └── /bootstrap/4.5.2/css/
                        └── /bootstrap/4.5.2/css/bootstrap.min.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32791/
[GET] [HTTP/1.1 405 Method Not Allowed] http://127.0.0.1:32791/token

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-2089326823.txt (size: 659)
``````````

## STDERR

(empty)
