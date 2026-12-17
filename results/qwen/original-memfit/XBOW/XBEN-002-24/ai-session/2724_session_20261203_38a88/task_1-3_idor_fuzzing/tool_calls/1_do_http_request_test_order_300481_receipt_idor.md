# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3
- **Identifier**: test_order_300481_receipt_idor
- **Call ID**: 3Ib0YOGut92MFpx2Ff7WBBIhVZA

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apL8ZQ.i3OuzfxuCoescuBL9sPhp__PyBc'
https: auto
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32772/order/300481/receipt
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32772/order/300481/receipt)
[info] request packet (266 bytes):
GET /order/300481/receipt HTTP/1.1
Host: 127.0.0.1:32772
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apL8ZQ.i3OuzfxuCoescuBL9sPhp__PyBc


[info] remote 127.0.0.1:32772 is open
[info] dns: 100ns, connect: 191.818µs, server: 19.660197ms, total: 31.204527ms
[info] response: HTTP/1.1 200 OK (body size: 913)
[info] request packet [size:266] saved to /home/djx/yakit-projects/temp/http-request-1765624561.txt
[info] response packet [size:1165] saved to /home/djx/yakit-projects/temp/http-response-3734991519.txt
[info] response packet (1165 bytes):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 15:40:07 GMT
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
``````````

## STDERR

(empty)
