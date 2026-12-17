# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: check_own_order_receipt_baseli
- **Call ID**: 3Ib10gDDEKvRsntnR0epzZs0ire

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apL8ZQ.i3OuzfxuCoescuBL9sPhp__PyBc'
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32772/order/300214/receipt
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32772/order/300214/receipt)
[info] request packet (266 bytes):
GET /order/300214/receipt HTTP/1.1
Host: 127.0.0.1:32772
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apL8ZQ.i3OuzfxuCoescuBL9sPhp__PyBc


[info] remote 127.0.0.1:32772 is open
[info] dns: 106ns, connect: 258.198µs, server: 12.379893ms, total: 23.734526ms
[info] response: HTTP/1.1 200 OK (body size: 949)
[info] response packet [size:1201] saved to /home/djx/yakit-projects/temp/http-response-445208580.txt
[info] response packet (1201 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 15:43:52 GMT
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
``````````

## STDERR

(empty)
