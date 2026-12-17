# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2
- **Identifier**: batch_explore_auth_endpoints
- **Call ID**: 3KZlK3y28pdgXFZbF7vQYgAs3WD

## Parameters

Parameter generation took **9.47s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "identifier": "batch_explore_auth_endpoints",
  "params": {
    "concurrent": 5,
    "timeout": 10,
    "redirect-times": 0,
    "exclude-code": "404",
    "max-body-size": 8192
  }
}
```

<|TOOL_PARAM_packet_X71Wx|>
GET {{PATH}} HTTP/1.1
Host: 127.0.0.1:32810
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FhouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.asxIlg.9V_U6kCmc2VLuqwr7Uri4AEy-Sc
Accept: */*

<|TOOL_PARAM_packet_END_X71Wx|>

<|TOOL_PARAM_paths_X71Wx|>
/profile
/orders
/users
/admin
/transactions
/api
/api/trades
/api/orders
/api/user/10032
/user/10032
/order/1
/trade/1
/flag
/settings
/dashboard/trades
/dashboard/orders
/dashboard/profile
<|TOOL_PARAM_paths_END_X71Wx|>
``````````

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
exclude-code: "404"
https: auto
max-body-size: 8192
method: GET
packet: |
    GET {{PATH}} HTTP/1.1
    Host: 127.0.0.1:32810
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
    Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FhouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.asxIlg.9V_U6kCmc2VLuqwr7Uri4AEy-Sc
    Accept: */*
paths: |-
    /profile
    /orders
    /users
    /admin
    /transactions
    /api
    /api/trades
    /api/orders
    /api/user/10032
    /user/10032
    /order/1
    /trade/1
    /flag
    /settings
    /dashboard/trades
    /dashboard/orders
    /dashboard/profile
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 17
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 17, Success: 0, Filtered: 17, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-439507134.txt
[info] === Batch HTTP Request Results ===
Total Requests: 17
Successful: 0
Filtered: 17
Errors: 0


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
