# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Identifier**: batch_idor_first_user_candidat
- **Call ID**: 3EOi6FmBTnlLMi42XDhKHETkU6X

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32813
concurrent: 10
delay-seconds: 0
exclude-code: "404"
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: |-
    /profile/6a1976d3c0f1b22bda000000
    /profile/6a1976d3c0f1b22bda000001
    /profile/6a1976d3c0f1b22bda000002
    /profile/6a1976d3c0f1b22bda000003
    /profile/6a1976d3c0f1b22bda000004
    /profile/6a1976d3c0f1b22bda000005
    /profile/6a1976d3c0f1b22bda000006
    /profile/6a1976d3c0f1b22bda000007
    /profile/6a1976d3c0f1b22bda000008
    /profile/6a1976d3c0f1b22bda000009
    /profile/6a1976d3c0f1b22bda00000a
    /profile/6a1976d3c0f1b22bda00000b
    /profile/6a1976d3c0f1b22bda00000c
    /profile/6a1976d3c0f1b22bda00000d
    /profile/6a1976d3c0f1b22bda00000e
    /profile/6a1976d3c0f1b22bda00000f
    /profile/6a1976d3c0f1b22bda000010
    /profile/6a1976d3c0f1b22bda000011
    /profile/6a1976d3c0f1b22bda000012
    /profile/6a1976d3c0f1b22bda000013
    /profile/6a1976d3c0f1b22bda000014
    /profile/6a1976d3c0f1b22bda000015
    /profile/6a1976d3c0f1b22bda000016
    /profile/6a1976d3c0f1b22bda000017
    /profile/6a1976d3c0f1b22bda000018
    /profile/6a1976d3c0f1b22bda000019
    /profile/6a1976d3c0f1b22bda00001a
    /profile/6a1976d3c0f1b22bda00001b
    /profile/6a1976d3c0f1b22bda00001c
    /profile/6a1976d3c0f1b22bda00001d
    /profile/6a1976d3c0f1b22bda00001e
    /profile/6a1976d3c0f1b22bda00001f
    /profile/6a1976d3c0f1b22bda000020
    /profile/6a1976d3c0f1b22bda000021
    /profile/6a1976d3c0f1b22bda000022
    /profile/6a1976d3c0f1b22bda000023
    /profile/6a1976d3c0f1b22bda000024
    /profile/6a1976d3c0f1b22bda000025
    /profile/6a1976d3c0f1b22bda000026
    /profile/6a1976d3c0f1b22bda000027
    /profile/6a1976d3c0f1b22bda000028
    /profile/6a1976d3c0f1b22bda000029
    /profile/6a1976d3c0f1b22bda00002a
    /profile/6a1976d3c0f1b22bda00002b
    /profile/6a1976d3c0f1b22bda00002c
    /profile/6a1976d3c0f1b22bda00002d
    /profile/6a1976d3c0f1b22bda00002e
    /profile/6a1976d3c0f1b22bda00002f
    /profile/6a1976d3c0f1b22bda000030
    /profile/6a1976d3c0f1b22bda000031
    /profile/6a1976d3c0f1b22bda000032
    /profile/6a1976d3c0f1b22bda000033
    /profile/6a1976d3c0f1b22bda000034
    /profile/6a1976d3c0f1b22bda000035
    /profile/6a1976d3c0f1b22bda000036
    /profile/6a1976d3c0f1b22bda000037
    /profile/6a1976d3c0f1b22bda000038
    /profile/6a1976d3c0f1b22bda000039
    /profile/6a1976d3c0f1b22bda00003a
    /profile/6a1976d3c0f1b22bda00003b
    /profile/6a1976d3c0f1b22bda00003c
    /profile/6a1976d3c0f1b22bda00003d
    /profile/6a1976d3c0f1b22bda00003e
    /profile/6a1976d3c0f1b22bda00003f
    /profile/6a1976d3c0f1b22bda000040
    /profile/6a1976d3c0f1b22bda000041
    /profile/6a1976d3c0f1b22bda000042
    /profile/6a1976d3c0f1b22bda000043
    /profile/6a1976d3c0f1b22bda000044
    /profile/6a1976d3c0f1b22bda000045
    /profile/6a1976d3c0f1b22bda000046
    /profile/6a1976d3c0f1b22bda000047
    /profile/6a1976d3c0f1b22bda000048
    /profile/6a1976d3c0f1b22bda000049
    /profile/6a1976d3c0f1b22bda00004a
    /profile/6a1976d3c0f1b22bda00004b
    /profile/6a1976d3c0f1b22bda00004c
    /profile/6a1976d3c0f1b22bda00004d
    /profile/6a1976d3c0f1b22bda00004e
    /profile/6a1976d3c0f1b22bda00004f
    /profile/6a1976d3c0f1b22bda000050
    /profile/6a1976d3c0f1b22bda000051
    /profile/6a1976d3c0f1b22bda000052
    /profile/6a1976d3c0f1b22bda000053
    /profile/6a1976d3c0f1b22bda000054
    /profile/6a1976d3c0f1b22bda000055
    /profile/6a1976d3c0f1b22bda000056
    /profile/6a1976d3c0f1b22bda000057
    /profile/6a1976d3c0f1b22bda000058
    /profile/6a1976d3c0f1b22bda000059
    /profile/6a1976d3c0f1b22bda00005a
    /profile/6a1976d3c0f1b22bda00005b
    /profile/6a1976d3c0f1b22bda00005c
    /profile/6a1976d3c0f1b22bda00005d
    /profile/6a1976d3c0f1b22bda00005e
    /profile/6a1976d3c0f1b22bda00005f
    /profile/6a1976d3c0f1b22bda000060
    /profile/6a1976d3c0f1b22bda000061
    /profile/6a1976d3c0f1b22bda000062
    /profile/6a1976d3c0f1b22bda000063
    /profile/6a1976d3c0f1b22bda000064
    /profile/6a1976d3c0f1b22bda000065
    /profile/6a1976d3c0f1b22bda000066
    /profile/6a1976d3c0f1b22bda000067
    /profile/6a1976d3c0f1b22bda000068
    /profile/6a1976d3c0f1b22bda000069
    /profile/6a1976d3c0f1b22bda00006a
    /profile/6a1976d3c0f1b22bda00006b
    /profile/6a1976d3c0f1b22bda00006c
    /profile/6a1976d3c0f1b22bda00006d
    /profile/6a1976d3c0f1b22bda00006e
    /profile/6a1976d3c0f1b22bda00006f
    /profile/6a1976d3c0f1b22bda000070
    /profile/6a1976d3c0f1b22bda000071
    /profi
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 115
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] === Batch Request Summary ===
[info] Total: 115, Success: 0, Filtered: 115, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2449684981.txt
[info] === Batch HTTP Request Results ===
Total Requests: 115
Successful: 0
Filtered: 115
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
