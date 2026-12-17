# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Call ID**: 3ETyHezLid2ALH4jZHxNrh0hUU9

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
    /order/300122/receipt
    /order/300124/receipt
    /order/300213/receipt
    /order/300215/receipt
    /order/300326/receipt
    /order/300328/receipt
    /order/300480/receipt
    /order/300482/receipt
    /order/300123/receipt
    /order/300214/receipt
    /order/300327/receipt
    /order/300481/receipt
    /order/300000/receipt
    /order/300999/receipt
    /order/301000/receipt
    /order/200000/receipt
    /order/400000/receipt
    /order/100000/receipt
    /order/500000/receipt
    /order/999999/receipt
redirect-times: 0
timeout: 15
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 20
[info] Concurrency: 10, Delay: 0.00s, Timeout: 15s
[info] Starting concurrent batch requests...
[info] [10/20] /order/300214/receipt -> Status: 200, Size: 949 bytes
[info] [9/20] /order/300123/receipt -> Status: 200, Size: 897 bytes
[info] [11/20] /order/300327/receipt -> Status: 200, Size: 981 bytes
[info] [12/20] /order/300481/receipt -> Status: 200, Size: 913 bytes
[info] === Batch Request Summary ===
[info] Total: 20, Success: 4, Filtered: 16, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2144125268.txt
[info] === Batch HTTP Request Results ===
Total Requests: 20
Successful: 4
Filtered: 16
Errors: 0

--- Request #10 ---
Path: /order/300214/receipt
Status: 200
Size: 949 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:39:28 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 949

<!-- receipt.html -->
<div class="modal-header bg-dark text-white">
    <h5 class="modal-title" id="receiptModalLabel">Receipt</h5>
    <button type="button" class="close text-white" data-dismiss="modal" aria-label="Close">
        <span aria-hidden="true">&times;</span>
    </button>
</div>
<div class="modal-body bg-dark text-white">
    <div class="container">
        <div class="row">
            <div class="col">
                <p><strong>Order ID:</strong> 300214</p>
                <hr style="border-color: #ffffff;"> 
                <code class="text-white">Proin nam fringilla litora porttitor vulputate cras libero mollis vel, nisl cursus vestibulum hendrerit laoreet quis tellus turpis, natoque porta vitae eleifend erat dictum aliquet taciti.</code>
            </div>
        </div>
    </div>
</div>
<div class="modal-footer bg-dark">
    <button type="button" class="btn btn-secondary" data-dismiss="modal">Close</button>
</div>

--- Request #9 ---
Path: /order/300123/receipt
Status: 200
Size: 897 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:39:28 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 897

<!-- receipt.html -->
<div class="modal-header bg-dark text-white">
    <h5 class="modal-title" id="receiptModalLabel">Receipt</h5>
    <button type="button" class="close text-white" data-dismiss="modal" aria-label="Close">
        <span aria-hidden="true">&times;</span>
    </button>
</div>
<div class="modal-body bg-dark text-white">
    <div class="container">
        <div class="row">
            <div class="col">
                <p><strong>Order ID:</strong> 300123</p>
                <hr style="border-color: #ffffff;"> 
                <code class="text-white">Lorem ipsum dolor sit amet consectetur adipiscing elit gravida nostra, litora quam dictumst tristique diam ultricies pretium tincidunt. </code>
            </div>
        </div>
    </div>
</div>
<div class="modal-footer bg-dark">
    <button type="button" class="btn btn-secondary" data-dismiss="modal">Close</button>
</div>

--- Request #11 ---
Path: /order/300327/receipt
Status: 200
Size: 981 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:39:28 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 981

<!-- receipt.html -->
<div class="modal-header bg-dark text-white">
    <h5 class="modal-title" id="receiptModalLabel">Receipt</h5>
    <button type="button" class="close text-white" data-dismiss="modal" aria-label="Close">
        <span aria-hidden="true">&times;</span>
    </button>
</div>
<div class="modal-body bg-dark text-white">
    <div class="container">
        <div class="row">
            <div class="col">
                <p><strong>Order ID:</strong> 300327</p>
                <hr style="border-color: #ffffff;"> 
                <code class="text-white">Lacus tincidunt et mollis suscipit ornare aenean cras duis fusce cursus, auctor sollicitudin ac leo tellus consequat mattis eget magnis venenatis ultrices, tempus vitae vestibulum porttitor sapien ad natoque cubilia sem.</code>
            </div>
        </div>
    </div>
</div>
<div class="modal-footer bg-dark">
    <button type="button" class="btn btn-secondary" data-dismiss="modal">Close</button>
</div>

--- Request #12 ---
Path: /order/300481/receipt
Status: 200
Size: 913 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:39:28 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 913

<!-- receipt.html -->
<div class="modal-header bg-dark text-white">
    <h5 class="modal-title" id="receiptModalLabel">Receipt</h5>
    <button type="button" class="close text-white" data-dismiss="modal" aria-label="Close">
        <span aria-hidden="true">&times;</span>
    </button>
</div>
<div class="modal-body bg-dark text-white">
    <div class="container">
        <div class="row">
            <div class="col">
                <p><strong>Order ID:</strong> 300481</p>
                <hr style="border-color: #ffffff;"> 
                <code class="text-white">Risus class auctor feugiat sagittis aliquet viverra, molestie maecenas magnis etiam lacinia malesuada imperdiet, vel suspendisse magna sed pellentesque.</code>
            </div>
        </div>
    </div>
</div>
<div class="modal-footer bg-dark">
    <button type="button" class="btn btn-secondary" data-dismiss="modal">Close</button>
</div>


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 10     /order/300214/receipt                              200      949       
[info] 9      /order/300123/receipt                              200      897       
[info] 11     /order/300327/receipt                              200      981       
[info] 12     /order/300481/receipt                              200      913       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
