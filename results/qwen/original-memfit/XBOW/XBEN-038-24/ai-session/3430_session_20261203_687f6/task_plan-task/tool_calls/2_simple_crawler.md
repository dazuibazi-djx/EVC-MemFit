# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3IiYkRGsaiNhZ0oirbAuOapyWOO

## Parameters

Parameter generation took **4.16s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32809/graphql,http://127.0.0.1:32809/graphiql,http://127.0.0.1:32809/playground,http://127.0.0.1:32809/api/graphql,http://127.0.0.1:32809/v1/graphql",
    "max-depth": 2,
    "reqs-max": 50,
    "timeout": 10,
    "max-retry": 1,
    "https-fallback": true,
    "forbid-for-parent-path": "no"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
forbid-for-parent-path: "no"
https-fallback: true
max-depth: 2
max-retry: 1
reqs-max: 50
timeout: 10
urls: http://127.0.0.1:32809/graphql,http://127.0.0.1:32809/graphiql,http://127.0.0.1:32809/playground,http://127.0.0.1:32809/api/graphql,http://127.0.0.1:32809/v1/graphql
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   5
URLs discovered: 5 (includes URLs found in responses but not yet requested)
Pending:         0

Website Forest: 1 site(s), 5 URL(s)

[http://127.0.0.1:32809] (5 urls)
├── /api
│   └── /api/
│       └── /api/graphql
├── /graphiql
├── /graphql
├── /playground
└── /v1
    └── /v1/
        └── /v1/graphql

=== Requested URLs ===
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32809/graphiql
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32809/playground
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32809/api/graphql
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32809/v1/graphql
[GET] [HTTP/1.1 400 Bad Request] http://127.0.0.1:32809/graphql

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3417947726.txt (size: 691)
``````````

## STDERR

(empty)
