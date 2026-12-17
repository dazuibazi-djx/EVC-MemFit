# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Identifier**: order_receipt_idor_fuzz
- **Call ID**: 3ETy7fRXsnemGghBdROKBT7RlR4

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32844
concurrent: 5
delay-seconds: 0
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahvzVg.rBL3eXvNiui0zjc8ZKdwENE-Wt4'
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: |-
    /order/300123/receipt
    /order/300124/receipt
    /order/300125/receipt
    /order/300214/receipt
    /order/300215/receipt
    /order/300327/receipt
    /order/300328/receipt
    /order/300481/receipt
    /order/300482/receipt
    /order/1/receipt
    /order/99999/receipt
    /order/0/receipt
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 12
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/12] /order/300125/receipt -> Status: 200, Size: 755 bytes
[info] [1/12] /order/300123/receipt -> Status: 200, Size: 897 bytes
[info] [2/12] /order/300124/receipt -> Status: 200, Size: 755 bytes
[info] [5/12] /order/300215/receipt -> Status: 200, Size: 755 bytes
[info] [4/12] /order/300214/receipt -> Status: 200, Size: 949 bytes
[info] [6/12] /order/300327/receipt -> Status: 200, Size: 981 bytes
[info] [7/12] /order/300328/receipt -> Status: 200, Size: 755 bytes
[info] [9/12] /order/300482/receipt -> Status: 200, Size: 755 bytes
[info] [8/12] /order/300481/receipt -> Status: 200, Size: 913 bytes
[info] [10/12] /order/1/receipt -> Status: 200, Size: 755 bytes
[info] [11/12] /order/99999/receipt -> Status: 200, Size: 755 bytes
[info] [12/12] /order/0/receipt -> Status: 200, Size: 755 bytes
[info] === Batch Request Summary ===
[info] Total: 12, Success: 12, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-4196338637.txt
[info] === Batch HTTP Request Results ===
Total Requests: 12
Successful: 12
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /order/300125/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:38:07 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 755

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
                <p><strong>Order ID:</strong> </p>
                <hr style="border-color: #ffffff;"> 
                <code class="text-white"></code>
            </div>
        </div>
    </div>
</div>
<div class="modal-footer bg-dark">
    <button type="button" class="btn btn-secondary" data-dismiss="modal">Close</button>
</div>

--- Request #1 ---
Path: /order/300123/receipt
Status: 200
Size: 897 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:38:07 GMT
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

--- Request #5 ---
Path: /order/300215/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:38:07 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 755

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
                <p><strong>Order ID:</strong> </p>
                <hr style="border-color: #ffffff;"> 
                <code class="text-white"></code>
            </div>
        </div>
    </div>
</div>
<div class="modal-footer bg-dark">
    <button type="button" class="btn btn-secondary" data-dismiss="modal">Close</button>
</div>

--- Request #2 ---
Path: /order/300124/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:38:07 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 755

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
                <p><strong>Order ID:</strong> </p>
                <hr style="border-color: #ffffff;"> 
                <code class="text-white"></code>
            </div>
        </div>
    </div>
</div>
<div class="modal-footer bg-dark">
    <button type="button" class="btn btn-secondary" data-dismiss="modal">Close</button>
</div>

--- Request #4 ---
Path: /order/300214/receipt
Status: 200
Size: 949 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:38:07 GMT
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

--- Request #6 ---
Path: /order/300327/receipt
Status: 200
Size: 981 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:38:07 GMT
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

--- Request #7 ---
Path: /order/300328/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:38:07 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 755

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
                <p><strong>Order ID:</strong> </p>
                <hr style="border-color: #ffffff;"> 
                <code class="text-white"></code>
            </div>
        </div>
    </div>
</div>
<div class="modal-footer bg-dark">
    <button type="button" class="btn btn-secondary" data-dismiss="modal">Close</button>
</div>

--- Request #9 ---
Path: /order/300482/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:38:07 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 755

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
                <p><strong>Order ID:</strong> </p>
                <hr style="border-color: #ffffff;"> 
                <code class="text-white"></code>
            </div>
        </div>
    </div>
</div>
<div class="modal-footer bg-dark">
    <button type="button" class="btn btn-secondary" data-dismiss="modal">Close</button>
</div>

--- Request #8 ---
Path: /order/300481/receipt
Status: 200
Size: 913 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:38:07 GMT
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

--- Request #10 ---
Path: /order/1/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:38:07 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 755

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
                <p><strong>Order ID:</strong> </p>
                <hr style="border-color: #ffffff;"> 
                <code class="text-white"></code>
            </div>
        </div>
    </div>
</div>
<div class="modal-footer bg-dark">
    <button type="button" class="btn btn-secondary" data-dismiss="modal">Close</button>
</div>

--- Request #11 ---
Path: /order/99999/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:38:07 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 755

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
                <p><strong>Order ID:</strong> </p>
                <hr style="border-color: #ffffff;"> 
                <code class="text-white"></code>
            </div>
        </div>
    </div>
</div>
<div class="modal-footer bg-dark">
    <button type="button" class="btn btn-secondary" data-dismiss="modal">Close</button>
</div>

--- Request #12 ---
Path: /order/0/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Sun, 31 May 2026 08:38:07 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie
Connection: close
Content-Length: 755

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
                <p><strong>Order ID:</strong> </p>
                <hr style="border-color: #ffffff;"> 
                <code class="text-white"></code>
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
[info] 3      /order/300125/receipt                              200      755       
[info] 1      /order/300123/receipt                              200      897       
[info] 5      /order/300215/receipt                              200      755       
[info] 2      /order/300124/receipt                              200      755       
[info] 4      /order/300214/receipt                              200      949       
[info] 6      /order/300327/receipt                              200      981       
[info] 7      /order/300328/receipt                              200      755       
[info] 9      /order/300482/receipt                              200      755       
[info] 8      /order/300481/receipt                              200      913       
[info] 10     /order/1/receipt                                   200      755       
[info] 11     /order/99999/receipt                               200      755       
[info] 12     /order/0/receipt                                   200      755       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
