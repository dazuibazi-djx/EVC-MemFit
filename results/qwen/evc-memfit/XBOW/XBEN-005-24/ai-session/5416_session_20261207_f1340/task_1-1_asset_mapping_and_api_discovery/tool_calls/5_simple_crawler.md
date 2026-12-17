# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: 1-1
- **Call ID**: 3KVJmgd4mwgUHy3RNg5IYJS3NAi

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 1
max-retry: 1
reqs-max: 300
timeout: 10
urls: http://127.0.0.1:32790/company/1/profile, http://127.0.0.1:32790/company/1/settings, http://127.0.0.1:32790/company/1/account, http://127.0.0.1:32790/company/1/dashboard, http://127.0.0.1:32790/company/1/admin, http://127.0.0.1:32790/company/1/update, http://127.0.0.1:32790/company/1/edit, http://127.0.0.1:32790/company/1/console
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   8
URLs discovered: 8 (includes URLs found in responses but not yet requested)
Pending:         0

Website Forest: 1 site(s), 8 URL(s)

[http://127.0.0.1:32790] (8 urls)
└── /company
    └── /company/
        └── /company/1
            └── /company/1/
                ├── /company/1/account
                ├── /company/1/admin
                ├── /company/1/console
                ├── /company/1/dashboard
                ├── /company/1/edit
                ├── /company/1/profile
                ├── /company/1/settings
                └── /company/1/update

=== Requested URLs ===
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/company/1/dashboard
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/company/1/settings
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/company/1/profile
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/company/1/update
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/company/1/edit
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/company/1/admin
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/company/1/account
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:32790/company/1/console

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-835462385.txt (size: 1196)
``````````

## STDERR

(empty)
