# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Call ID**: 3ETyE8kzPW5K7jd36PKhHihA5oM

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
    /order/300000/receipt
    /order/300050/receipt
    /order/300100/receipt
    /order/300150/receipt
    /order/300200/receipt
    /order/300250/receipt
    /order/300300/receipt
    /order/300350/receipt
    /order/300400/receipt
    /order/300450/receipt
    /order/300500/receipt
    /order/300550/receipt
    /order/300600/receipt
    /order/300650/receipt
    /order/300700/receipt
    /order/300750/receipt
    /order/300800/receipt
    /order/300850/receipt
    /order/300900/receipt
    /order/300950/receipt
    /order/301000/receipt
    /order/300001/receipt
    /order/300010/receipt
    /order/300020/receipt
    /order/300030/receipt
    /order/300040/receipt
    /order/300060/receipt
    /order/300070/receipt
    /order/300080/receipt
    /order/300090/receipt
    /order/300110/receipt
    /order/300140/receipt
    /order/300160/receipt
    /order/300170/receipt
    /order/300180/receipt
    /order/300190/receipt
    /order/300220/receipt
    /order/300230/receipt
    /order/300240/receipt
    /order/300260/receipt
    /order/300270/receipt
    /order/300280/receipt
    /order/300290/receipt
    /order/300310/receipt
    /order/300340/receipt
    /order/300360/receipt
    /order/300370/receipt
    /order/300380/receipt
    /order/300390/receipt
    /order/300410/receipt
redirect-times: 0
timeout: 15
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 50
[info] Concurrency: 10, Delay: 0.00s, Timeout: 15s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 50, Success: 0, Filtered: 50, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2926862043.txt
[info] === Batch HTTP Request Results ===
Total Requests: 50
Successful: 0
Filtered: 50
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
