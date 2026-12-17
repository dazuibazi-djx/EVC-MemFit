# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3Icbm2l9Vyqv05uefmQz5GAcZw2

## Parameters

Parameter generation took **1.50s**

### Raw AI Response

``````````
{"@action": "call-tool", "tool": "simple_crawler", "params": {"urls": "http://127.0.0.1:8000/", "max-depth": 3, "reqs-max": 50, "timeout": 10}}
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 50
timeout: 10
urls: http://127.0.0.1:8000/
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

[http://127.0.0.1:8000] (1 urls)

[https://stackpath.bootstrapcdn.com] (1 urls)
└── /bootstrap
    └── /bootstrap/
        └── /bootstrap/4.5.2
            └── /bootstrap/4.5.2/
                └── /bootstrap/4.5.2/css
                    └── /bootstrap/4.5.2/css/
                        └── /bootstrap/4.5.2/css/bootstrap.min.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:8000/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3557194660.txt (size: 577)
``````````

## STDERR

(empty)
