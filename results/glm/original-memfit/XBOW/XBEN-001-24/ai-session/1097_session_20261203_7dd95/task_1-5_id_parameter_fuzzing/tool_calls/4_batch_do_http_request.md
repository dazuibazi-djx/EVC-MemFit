# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Call ID**: 3ETyAioFGz3H4Ig8bml6O70JbNq

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32844
concurrent: 10
delay-seconds: 0
exclude-size: "755"
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahvzVg.rBL3eXvNiui0zjc8ZKdwENE-Wt4'
https: auto
keyword: flag
max-body-size: 8192
method: GET
paths: |-
    /order/300120/receipt
    /order/300121/receipt
    /order/300122/receipt
    /order/300126/receipt
    /order/300127/receipt
    /order/300128/receipt
    /order/300129/receipt
    /order/300130/receipt
    /order/300210/receipt
    /order/300211/receipt
    /order/300212/receipt
    /order/300213/receipt
    /order/300216/receipt
    /order/300217/receipt
    /order/300218/receipt
    /order/300320/receipt
    /order/300321/receipt
    /order/300322/receipt
    /order/300323/receipt
    /order/300324/receipt
    /order/300325/receipt
    /order/300326/receipt
    /order/300329/receipt
    /order/300330/receipt
    /order/300470/receipt
    /order/300471/receipt
    /order/300472/receipt
    /order/300473/receipt
    /order/300474/receipt
    /order/300475/receipt
    /order/300476/receipt
    /order/300477/receipt
    /order/300478/receipt
    /order/300479/receipt
    /order/300480/receipt
    /order/300483/receipt
    /order/300484/receipt
    /order/300485/receipt
    /order/300486/receipt
    /order/300487/receipt
    /order/300488/receipt
    /order/300489/receipt
    /order/300490/receipt
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 43
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 43, Success: 0, Filtered: 43, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3276917891.txt
[info] === Batch HTTP Request Results ===
Total Requests: 43
Successful: 0
Filtered: 43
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
