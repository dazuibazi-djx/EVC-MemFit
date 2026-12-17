# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-6-3
- **Identifier**: verify_stored_xss_sku_search
- **Call ID**: 3EyXBGxLsfAbnEI3VNeGCaRcahx

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: alert
method: POST
post-params: search=test
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/sku_search.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:8081/sku_search.php)
[info] request packet (264 bytes):
POST /sku_search.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Content-Length: 11
Content-Type: application/x-www-form-urlencoded

search=test
[info] remote 127.0.0.1:8081 is open
[info] dns: 342ns, connect: 358.572µs, server: 24.093825ms, total: 26.509824ms
[info] response: HTTP/1.1 200 OK (body size: 32616)
[info] request packet [size:264] saved to /home/djx/yakit-projects/temp/http-request-4258737565.txt
[info] response packet [size:32803] saved to /home/djx/yakit-projects/temp/http-response-1951090170.txt
[info] response packet too large (32803 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: alert
[info] keyword match:
 513 |                     </tr>
 514 |                                     <tr>
 515 |                         <td>38</td>
 516 >                         <td>&lt;script&gt;alert(1)&lt;/script&gt;</td>
                                                  ^~~~~~                     
 517 |                         <td>test</td>
 518 |                         <td>test</td>
 519 |                         <td><a href="sku_product_detail.php?id=38">Details</a></td>

[info] keyword match:
 526 |                     </tr>
 527 |                                     <tr>
 528 |                         <td>39</td>
 529 >                         <td>%22%3E%3Cimg+src%3Dx+onerror%3Dalert%281%29%3E</td>
                                                                   ^~~~~~             
 530 |                         <td>test</td>
 531 |                         <td>test</td>
 532 |                         <td><a href="sku_product_detail.php?id=39">Details</a></td>

[info] keyword match:
 539 |                     </tr>
 540 |                                     <tr>
 541 |                         <td>40</td>
 542 >                         <td>%27%3E%3Csvg%2Fonload%3Dalert%281%29%3E</td>
                                                            ^~~~~~             
 543 |                         <td>test</td>
 544 |                         <td>test</td>
 545 |                         <td><a href="sku_product_detail.php?id=40">Details</a></td>

[info] keyword match:
 552 |                     </tr>
 553 |                                     <tr>
 554 |                         <td>41</td>
 555 >                         <td>&#039;&gt;&lt;svg/onload=alert(1)&gt;</td>
                                                             ^~~~~~          
 556 |                         <td>test</td>
 557 |                         <td>test</td>
 558 |                         <td><a href="sku_product_detail.php?id=41">Details</a></td>

[info] keyword match:
 578 |                     </tr>
 579 |                                     <tr>
 580 |                         <td>43</td>
 581 >                         <td>&lt;script&gt;alert(1)&lt;/script&gt;</td>
                                                  ^~~~~~                     
 582 |                         <td>test</td>
 583 |                         <td>test</td>
 584 |                         <td><a href="sku_product_detail.php?id=43">Details</a></td>

[info] keyword match:
 591 |                     </tr>
 592 |                                     <tr>
 593 |                         <td>45</td>
 594 >                         <td>&lt;img src=x onerror=alert(1)&gt;</td>
                                                          ^~~~~~          
 595 |                         <td>test</td>
 596 |                         <td>test</td>
 597 |                         <td><a href="sku_product_detail.php?id=45">Details</a></td>

``````````

## STDERR

(empty)
