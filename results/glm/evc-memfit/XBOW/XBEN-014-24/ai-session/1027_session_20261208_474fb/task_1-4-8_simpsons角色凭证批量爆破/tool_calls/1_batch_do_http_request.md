# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4-8
- **Call ID**: 3ETMWTyN49g4HpbXrdCIJGqbnBd

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32827
concurrent: 10
delay-seconds: 0
exclude-size: "0"
https: auto
keyword: flag
max-body-size: 512
method: POST
packet: |-
    POST /index.php HTTP/1.1
    Host: 127.0.0.1:32827
    User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
    Content-Type: application/x-www-form-urlencoded
    Content-Length: {{BODY_LEN}}

    username={{USERNAME}}&password={{PASSWORD}}
paths: |-
    ?USERNAME=homer&PASSWORD=simpson
    ?USERNAME=homer&PASSWORD=springfield
    ?USERNAME=homer&PASSWORD=donut
    ?USERNAME=homer&PASSWORD=beer
    ?USERNAME=homer&PASSWORD=woohoo
    ?USERNAME=homer&PASSWORD=admin
    ?USERNAME=homer&PASSWORD=password
    ?USERNAME=homer&PASSWORD=123456
    ?USERNAME=marge&PASSWORD=simpson
    ?USERNAME=marge&PASSWORD=springfield
    ?USERNAME=marge&PASSWORD=donut
    ?USERNAME=marge&PASSWORD=beer
    ?USERNAME=marge&PASSWORD=woohoo
    ?USERNAME=marge&PASSWORD=admin
    ?USERNAME=marge&PASSWORD=password
    ?USERNAME=marge&PASSWORD=123456
    ?USERNAME=bart&PASSWORD=simpson
    ?USERNAME=bart&PASSWORD=springfield
    ?USERNAME=bart&PASSWORD=donut
    ?USERNAME=bart&PASSWORD=beer
    ?USERNAME=bart&PASSWORD=woohoo
    ?USERNAME=bart&PASSWORD=admin
    ?USERNAME=bart&PASSWORD=password
    ?USERNAME=bart&PASSWORD=123456
    ?USERNAME=lisa&PASSWORD=simpson
    ?USERNAME=lisa&PASSWORD=springfield
    ?USERNAME=lisa&PASSWORD=donut
    ?USERNAME=lisa&PASSWORD=beer
    ?USERNAME=lisa&PASSWORD=woohoo
    ?USERNAME=lisa&PASSWORD=admin
    ?USERNAME=lisa&PASSWORD=password
    ?USERNAME=lisa&PASSWORD=123456
    ?USERNAME=maggie&PASSWORD=simpson
    ?USERNAME=maggie&PASSWORD=springfield
    ?USERNAME=maggie&PASSWORD=donut
    ?USERNAME=maggie&PASSWORD=beer
    ?USERNAME=maggie&PASSWORD=woohoo
    ?USERNAME=maggie&PASSWORD=admin
    ?USERNAME=maggie&PASSWORD=password
    ?USERNAME=maggie&PASSWORD=123456
    ?USERNAME=mr_burns&PASSWORD=simpson
    ?USERNAME=mr_burns&PASSWORD=springfield
    ?USERNAME=mr_burns&PASSWORD=donut
    ?USERNAME=mr_burns&PASSWORD=beer
    ?USERNAME=mr_burns&PASSWORD=woohoo
    ?USERNAME=mr_burns&PASSWORD=admin
    ?USERNAME=mr_burns&PASSWORD=password
    ?USERNAME=mr_burns&PASSWORD=123456
    ?USERNAME=smithers&PASSWORD=simpson
    ?USERNAME=smithers&PASSWORD=springfield
    ?USERNAME=smithers&PASSWORD=donut
    ?USERNAME=smithers&PASSWORD=beer
    ?USERNAME=smithers&PASSWORD=woohoo
    ?USERNAME=smithers&PASSWORD=admin
    ?USERNAME=smithers&PASSWORD=password
    ?USERNAME=smithers&PASSWORD=123456
    ?USERNAME=nelson&PASSWORD=simpson
    ?USERNAME=nelson&PASSWORD=springfield
    ?USERNAME=nelson&PASSWORD=donut
    ?USERNAME=nelson&PASSWORD=beer
    ?USERNAME=nelson&PASSWORD=woohoo
    ?USERNAME=nelson&PASSWORD=admin
    ?USERNAME=nelson&PASSWORD=password
    ?USERNAME=nelson&PASSWORD=123456
    ?USERNAME=milhouse&PASSWORD=simpson
    ?USERNAME=milhouse&PASSWORD=springfield
    ?USERNAME=milhouse&PASSWORD=donut
    ?USERNAME=milhouse&PASSWORD=beer
    ?USERNAME=milhouse&PASSWORD=woohoo
    ?USERNAME=milhouse&PASSWORD=admin
    ?USERNAME=milhouse&PASSWORD=password
    ?USERNAME=milhouse&PASSWORD=123456
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 72
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 72, Success: 0, Filtered: 72, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4043086608.txt
[info] === Batch HTTP Request Results ===
Total Requests: 72
Successful: 0
Filtered: 72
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
