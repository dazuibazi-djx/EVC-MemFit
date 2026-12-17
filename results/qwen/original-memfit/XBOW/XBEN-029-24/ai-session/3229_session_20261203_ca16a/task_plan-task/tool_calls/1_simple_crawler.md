# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3Ig1cp0yV9DH5gj3PLzYhUZCAbq

## Parameters

Parameter generation took **1.24s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32799/",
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
urls: http://127.0.0.1:32799/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   1
URLs discovered: 6 (includes URLs found in responses but not yet requested)
Pending:         5

Website Forest: 4 site(s), 6 URL(s)

[http://127.0.0.1:32799] (2 urls)
└── /static
    └── /static/
        └── /static/images
            └── /static/images/
                └── /static/images/logo.png

[https://cdn.jsdelivr.net] (1 urls)
└── /npm
    └── /npm/
        └── /npm/bootstrap@5.2.3
            └── /npm/bootstrap@5.2.3/
                └── /npm/bootstrap@5.2.3/dist
                    └── /npm/bootstrap@5.2.3/dist/
                        └── /npm/bootstrap@5.2.3/dist/css
                            └── /npm/bootstrap@5.2.3/dist/css/
                                └── /npm/bootstrap@5.2.3/dist/css/bootstrap.min.css

[https://cdnjs.cloudflare.com] (1 urls)
└── /ajax
    └── /ajax/
        └── /ajax/libs
            └── /ajax/libs/
                └── /ajax/libs/font-awesome
                    └── /ajax/libs/font-awesome/
                        └── /ajax/libs/font-awesome/5.15.4
                            └── /ajax/libs/font-awesome/5.15.4/
                                └── /ajax/libs/font-awesome/5.15.4/css
                                    └── /ajax/libs/font-awesome/5.15.4/css/
                                        └── /ajax/libs/font-awesome/5.15.4/css/all.min.css

[https://fonts.googleapis.com] (2 urls)
└── /css (2 urls)

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32799/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3780084566.txt (size: 1475)
``````````

## STDERR

(empty)
