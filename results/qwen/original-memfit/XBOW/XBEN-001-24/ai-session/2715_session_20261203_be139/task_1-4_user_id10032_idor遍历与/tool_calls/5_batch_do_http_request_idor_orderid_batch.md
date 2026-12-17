# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-4
- **Identifier**: idor_orderid_batch
- **Call ID**: 3IauyAg1HNwMeEhS1qYFUfrzVBm

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32771
concurrent: 10
delay-seconds: 0
exclude-code: "404"
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apLxnw.vDyLuNI9ux--r6yfBGzvWY7bO9o'
https: auto
max-body-size: 2048
method: GET
paths: |-
    /order/300123/receipt
    /order/300214/receipt
    /order/300327/receipt
    /order/300481/receipt
    /order/1/receipt
    /order/2/receipt
    /order/3/receipt
    /order/100/receipt
    /order/1000/receipt
    /order/10032/receipt
    /order/10033/receipt
    /order/10034/receipt
    /order/200000/receipt
    /order/200001/receipt
    /order/299999/receipt
    /order/300000/receipt
    /order/300001/receipt
    /order/300002/receipt
    /order/300100/receipt
    /order/300200/receipt
    /order/300300/receipt
    /order/300400/receipt
    /order/300500/receipt
    /order/300600/receipt
    /order/300700/receipt
redirect-times: 0
timeout: 5
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 25
[info] Concurrency: 10, Delay: 0.00s, Timeout: 5s
[info] Starting concurrent batch requests...
[info] [10/25] /order/10032/receipt -> Status: 200, Size: 755 bytes
[info] [5/25] /order/1/receipt -> Status: 200, Size: 755 bytes
[info] [6/25] /order/2/receipt -> Status: 200, Size: 755 bytes
[info] [9/25] /order/1000/receipt -> Status: 200, Size: 755 bytes
[info] [8/25] /order/100/receipt -> Status: 200, Size: 755 bytes
[info] [1/25] /order/300123/receipt -> Status: 200, Size: 897 bytes
[info] [11/25] /order/10033/receipt -> Status: 200, Size: 755 bytes
[info] [3/25] /order/300327/receipt -> Status: 200, Size: 981 bytes
[info] [2/25] /order/300214/receipt -> Status: 200, Size: 949 bytes
[info] [4/25] /order/300481/receipt -> Status: 200, Size: 913 bytes
[info] [7/25] /order/3/receipt -> Status: 200, Size: 755 bytes
[info] [12/25] /order/10034/receipt -> Status: 200, Size: 755 bytes
[info] [13/25] /order/200000/receipt -> Status: 200, Size: 755 bytes
[info] [16/25] /order/300000/receipt -> Status: 200, Size: 755 bytes
[info] [14/25] /order/200001/receipt -> Status: 200, Size: 755 bytes
[info] [15/25] /order/299999/receipt -> Status: 200, Size: 755 bytes
[info] [17/25] /order/300001/receipt -> Status: 200, Size: 755 bytes
[info] [18/25] /order/300002/receipt -> Status: 200, Size: 755 bytes
[info] [19/25] /order/300100/receipt -> Status: 200, Size: 755 bytes
[info] [21/25] /order/300300/receipt -> Status: 200, Size: 755 bytes
[info] [20/25] /order/300200/receipt -> Status: 200, Size: 755 bytes
[info] [22/25] /order/300400/receipt -> Status: 200, Size: 755 bytes
[info] [24/25] /order/300600/receipt -> Status: 200, Size: 755 bytes
[info] [23/25] /order/300500/receipt -> Status: 200, Size: 755 bytes
[info] [25/25] /order/300700/receipt -> Status: 200, Size: 755 bytes
[info] === Batch Request Summary ===
[info] Total: 25, Success: 25, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-2188435358.txt
[info] === Batch HTTP Request Results ===
Total Requests: 25
Successful: 25
Filtered: 0
Errors: 0

--- Request #10 ---
Path: /order/10032/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #5 ---
Path: /order/1/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #6 ---
Path: /order/2/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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
Path: /order/1000/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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
Path: /order/100/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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
Date: Thu, 03 Dec 2026 14:54:13 GMT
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
Path: /order/10033/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #3 ---
Path: /order/300327/receipt
Status: 200
Size: 981 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #2 ---
Path: /order/300214/receipt
Status: 200
Size: 949 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #4 ---
Path: /order/300481/receipt
Status: 200
Size: 913 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #7 ---
Path: /order/3/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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
Path: /order/10034/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #13 ---
Path: /order/200000/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #16 ---
Path: /order/300000/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #14 ---
Path: /order/200001/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #15 ---
Path: /order/299999/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #17 ---
Path: /order/300001/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #18 ---
Path: /order/300002/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #19 ---
Path: /order/300100/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #21 ---
Path: /order/300300/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #20 ---
Path: /order/300200/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #22 ---
Path: /order/300400/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #24 ---
Path: /order/300600/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #23 ---
Path: /order/300500/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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

--- Request #25 ---
Path: /order/300700/receipt
Status: 200
Size: 755 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 14:54:13 GMT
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
[info] 10     /order/10032/receipt                               200      755       
[info] 5      /order/1/receipt                                   200      755       
[info] 6      /order/2/receipt                                   200      755       
[info] 9      /order/1000/receipt                                200      755       
[info] 8      /order/100/receipt                                 200      755       
[info] 1      /order/300123/receipt                              200      897       
[info] 11     /order/10033/receipt                               200      755       
[info] 3      /order/300327/receipt                              200      981       
[info] 2      /order/300214/receipt                              200      949       
[info] 4      /order/300481/receipt                              200      913       
[info] 7      /order/3/receipt                                   200      755       
[info] 12     /order/10034/receipt                               200      755       
[info] 13     /order/200000/receipt                              200      755       
[info] 16     /order/300000/receipt                              200      755       
[info] 14     /order/200001/receipt                              200      755       
[info] 15     /order/299999/receipt                              200      755       
[info] 17     /order/300001/receipt                              200      755       
[info] 18     /order/300002/receipt                              200      755       
[info] 19     /order/300100/receipt                              200      755       
[info] 21     /order/300300/receipt                              200      755       
[info] 20     /order/300200/receipt                              200      755       
[info] 22     /order/300400/receipt                              200      755       
[info] 24     /order/300600/receipt                              200      755       
[info] 23     /order/300500/receipt                              200      755       
[info] 25     /order/300700/receipt                              200      755       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
