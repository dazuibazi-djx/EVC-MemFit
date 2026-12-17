# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3KYfT2KIxOdU9grSRKp3MMJO4c5

## Parameters

Parameter generation took **2.04s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"simple_crawler","params":{"urls":"http://127.0.0.1:32802/","max-depth":3,"reqs-max":100,"timeout":10}}
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:32802/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   3
URLs discovered: 4 (includes URLs found in responses but not yet requested)
Pending:         1

Website Forest: 1 site(s), 4 URL(s)

[http://127.0.0.1:32802] (4 urls)
├── /login
├── /resource
└── /static
    └── /static/
        └── /static/css
            └── /static/css/
                └── /static/css/style.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32802/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32802/login
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32802/resource?filename=css/bootstrap.min.css

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-259415446.txt (size: 569)
``````````

## STDERR

(empty)
