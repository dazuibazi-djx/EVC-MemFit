# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Call ID**: 3ETyG3zvZfDFFgSOZgcJKKWAnzv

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
    /order/300500/receipt
    /order/300510/receipt
    /order/300520/receipt
    /order/300530/receipt
    /order/300540/receipt
    /order/300560/receipt
    /order/300570/receipt
    /order/300580/receipt
    /order/300590/receipt
    /order/300610/receipt
    /order/300620/receipt
    /order/300630/receipt
    /order/300640/receipt
    /order/300660/receipt
    /order/300670/receipt
    /order/300680/receipt
    /order/300690/receipt
    /order/300710/receipt
    /order/300720/receipt
    /order/300730/receipt
    /order/300740/receipt
    /order/300760/receipt
    /order/300770/receipt
    /order/300780/receipt
    /order/300790/receipt
    /order/300810/receipt
    /order/300820/receipt
    /order/300830/receipt
    /order/300840/receipt
    /order/300860/receipt
    /order/300870/receipt
    /order/300880/receipt
    /order/300890/receipt
    /order/300910/receipt
    /order/300920/receipt
    /order/300930/receipt
    /order/300940/receipt
    /order/300960/receipt
    /order/300970/receipt
    /order/300980/receipt
    /order/300990/receipt
    /order/301010/receipt
    /order/301020/receipt
    /order/301030/receipt
    /order/301040/receipt
    /order/301050/receipt
    /order/301060/receipt
    /order/301070/receipt
    /order/301080/receipt
    /order/301090/receipt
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
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3906449198.txt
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
