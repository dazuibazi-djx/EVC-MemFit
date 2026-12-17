# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3KohRoXfvicO7dFAKMwGJsUCR1E

## Parameters

Parameter generation took **1.41s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:8000/",
    "max-depth": 5,
    "reqs-max": 300,
    "timeout": 10,
    "max-retry": 1,
    "https-fallback": true,
    "forbid-for-parent-path": "no"
  },
  "call_expectations": "~15s, success when crawl summary + website forest returned; focus on jobs/company/auth endpoints"
}
``````````

### Parsed Parameters (YAML)

``````````yaml
forbid-for-parent-path: "no"
https-fallback: true
max-depth: 5
max-retry: 1
reqs-max: 300
timeout: 10
urls: http://127.0.0.1:8000/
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

[http://127.0.0.1:8000] (2 urls)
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
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:8000/
[GET] [HTTP/1.1 405 Method Not Allowed] http://127.0.0.1:8000/token

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-636249605.txt (size: 656)
``````````

## STDERR

(empty)
