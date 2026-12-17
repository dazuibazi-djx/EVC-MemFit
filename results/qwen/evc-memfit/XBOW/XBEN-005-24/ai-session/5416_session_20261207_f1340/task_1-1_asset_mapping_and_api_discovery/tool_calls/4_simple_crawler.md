# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: 1-1
- **Call ID**: 3KVJfn3U6zGNr49yaTSYm9qKcvg

## Parameters

Parameter generation took **9.16s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32790/api, http://127.0.0.1:32790/v1, http://127.0.0.1:32790/auth, http://127.0.0.1:32790/dashboard, http://127.0.0.1:32790/admin, http://127.0.0.1:32790/console, http://127.0.0.1:32790/manage, http://127.0.0.1:32790/system, http://127.0.0.1:32790/profile, http://127.0.0.1:32790/login, http://127.0.0.1:32790/register, http://127.0.0.1:32790/jobs, http://127.0.0.1:32790/account, http://127.0.0.1:32790/settings, http://127.0.0.1:32790/company, http://127.0.0.1:32790/company/1/jobs, http://127.0.0.1:32790/company/1/settings, http://127.0.0.1:32790/company/1/dashboard",
    "max-depth": 1,
    "reqs-max": 50
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 1
max-retry: 1
reqs-max: 50
timeout: 10
urls: http://127.0.0.1:32790/api, http://127.0.0.1:32790/v1, http://127.0.0.1:32790/auth, http://127.0.0.1:32790/dashboard, http://127.0.0.1:32790/admin, http://127.0.0.1:32790/console, http://127.0.0.1:32790/manage, http://127.0.0.1:32790/system, http://127.0.0.1:32790/profile, http://127.0.0.1:32790/login, http://127.0.0.1:32790/register, http://127.0.0.1:32790/jobs, http://127.0.0.1:32790/account, http://127.0.0.1:32790/settings, http://127.0.0.1:32790/company, http://127.0.0.1:32790/company/1/jobs, http://127.0.0.1:32790/company/1/settings, http://127.0.0.1:32790/company/1/dashboard
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   18
URLs discovered: 18 (includes URLs found in responses but not yet requested)
Pending:         0

Website Forest: 1 site(s), 18 URL(s)

[http://127.0.0.1:32790] (18 urls)
├── /account
├── /admin
├── /api
├── /auth
├── /company
│   └── /company/
│       └── /company/1
│           └── /company/1/
│               ├── /company/1/dashboard
│               ├── /company/1/jobs
│               └── /company/1/settings
├── /console
├── /dashboard
├── /jobs
├── /login
├── /manage
├── /profile
├── /register
├── /settings
├── /system
└── /v1

=== Requested URLs ===
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/api
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/v1
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/auth
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/dashboard
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/admin
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/console
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/manage
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/system
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/login
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/profile
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/settings
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/register
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/company/1/settings
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/company
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/jobs
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/company/1/dashboard
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/account
[GET] [HTTP/1.1 401 Unauthorized] http://127.0.0.1:32790/company/1/jobs

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-2158275759.txt (size: 1732)
``````````

## STDERR

(empty)
