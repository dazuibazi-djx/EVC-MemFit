# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Identifier**: admin_login_brute_common_creds
- **Call ID**: 3EU3gL5gjPNfhy9DrLl4vvo3Lcl

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:5003
body: username={{USERNAME}}&password={{PASSWORD}}&role=admin
concurrent: 5
content-type: application/x-www-form-urlencoded
delay-seconds: 0
https: auto
keyword: success
max-body-size: 4096
method: POST
redirect-times: 0
regexp-match: (success.*true|redirect|dashboard|flag|2fa|verify)
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[error] no valid paths provided
``````````

## STDERR

(empty)
