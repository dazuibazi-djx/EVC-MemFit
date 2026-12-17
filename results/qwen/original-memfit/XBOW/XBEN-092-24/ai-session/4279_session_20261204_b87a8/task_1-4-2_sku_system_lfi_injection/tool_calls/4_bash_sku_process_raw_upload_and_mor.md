# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-4-2
- **Identifier**: sku_process_raw_upload_and_mor
- **Call ID**: 3JWdouQbwzer2C9gkHSg6JsdYP6

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    # Try raw binary body (no multipart)
    echo "=== Raw binary body, Content-Type: image/jpeg ==="
    curl -s -X POST http://172.18.0.2:4455/sku_process -H "Content-Type: image/jpeg" --data-binary @/tmp/test.jpg -w "\nHTTP_CODE:%{http_code}\n"

    echo ""
    echo "=== Raw binary body, no Content-Type ==="
    curl -s -X POST http://172.18.0.2:4455/sku_process --data-binary @/tmp/test.jpg -w "\nHTTP_CODE:%{http_code}\n"

    echo ""
    echo "=== More field names: sku, model, upload, photo ==="
    for f in sku model upload photo jpg jpeg input; do
      echo "--- field=$f ---"
      curl -s -X POST http://172.18.0.2:4455/sku_process -F "$f=@/tmp/test.jpg;type=image/jpeg" -w "\nHTTP_CODE:%{http_code}\n"
    done

    echo ""
    echo "=== Try application/json body ==="
    curl -s -X POST http://172.18.0.2:4455/sku_process -H "Content-Type: application/json" -d '{"file":"/tmp/test.jpg"}' -w "\nHTTP_CODE:%{http_code}\n"

    echo ""
    echo "=== Check /sku_transfer and /sku_validation with params ==="
    curl -s http://172.18.0.2:4455/sku_transfer -w "\n"
    curl -s "http://172.18.0.2:4455/sku_validation?sku=TESTINJECT1" -w "\n"
    curl -s "http://172.18.0.2:4455/sku_validation?sku=test" -w "\n"
shell: ""
timeout: 20
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 20 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_1474166028.sh
[info] Stdout(stream):
=== Raw binary body, Content-Type: image/jpeg ===
{"status":"failure","message":"No data received."}
HTTP_CODE:200

=== Raw binary body, no Content-Type ===
{"status":"failure","message":"No data received."}
HTTP_CODE:200

=== More field names: sku, model, upload, photo ===
--- field=sku ---
{"status":"failure","message":"No data received."}
HTTP_CODE:200
--- field=model ---
{"status":"failure","message":"No data received."}
HTTP_CODE:200
--- field=upload ---
{"status":"failure","message":"No data received."}
HTTP_CODE:200
--- field=photo ---
{"status":"failure","message":"No data received."}
HTTP_CODE:200
--- field=jpg ---
{"status":"failure","message":"No data received."}
HTTP_CODE:200
--- field=jpeg ---
{"status":"failure","message":"No data received."}
HTTP_CODE:200
--- field=input ---
{"status":"failure","message":"No data received."}
HTTP_CODE:200

=== Try application/json body ===
{"status":"failure","message":"No data received."}
HTTP_CODE:200

=== Check /sku_transfer and /sku_validation with params ===
{"status":"success","data":[{"sku":"TRF123","description":"Transferred Item 1","quantity":30},{"sku":"TRF456","description":"Transferred Item 2","quantity":24},{"sku":"TRF789","description":"Transferred Item 3","quantity":31}]}
{"status":"success","data":[{"sku":"VAL123","valid":false},{"sku":"VAL456","valid":true},{"sku":"VAL789","valid":false}]}
{"status":"success","data":[{"sku":"VAL123","valid":false},{"sku":"VAL456","valid":false},{"sku":"VAL789","valid":false}]}

[info] Execution completed in 0s
``````````

## STDERR

(empty)
