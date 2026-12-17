# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-3-5
- **Identifier**: test_sku_add_stored_xss_check
- **Call ID**: 3EycJmejacyyufowE9rflntqdpX

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: alert
method: GET
redirect-times: 3
show-request: "yes"
timeout: 10
url: http://127.0.0.1:8081/sku_system.php
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:8081/sku_system.php)
[info] request packet (183 bytes):
GET /sku_system.php HTTP/1.1
Host: 127.0.0.1:8081
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:8081 is open
[info] dns: 154ns, connect: 217.725µs, server: 29.697228ms, total: 31.348734ms
[info] response: HTTP/1.1 200 OK (body size: 33327)
[info] request packet [size:183] saved to /home/djx/yakit-projects/temp/http-request-3536502757.txt
[info] response packet [size:33514] saved to /home/djx/yakit-projects/temp/http-response-1560206042.txt
[info] response packet too large (33514 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: alert
[info] keyword match:
 508 |                 </tr>
 509 |                             <tr>
 510 |                     <td>38</td>
 511 >                     <td>&lt;script&gt;alert(1)&lt;/script&gt;</td>
                                              ^~~~~~                     
 512 |                     <td>test</td>
 513 |                     <td>test</td>
 514 |                     <td><a href="sku_product_detail.php?id=38">Details</a></td>

[info] keyword match:
 521 |                 </tr>
 522 |                             <tr>
 523 |                     <td>39</td>
 524 >                     <td>%22%3E%3Cimg+src%3Dx+onerror%3Dalert%281%29%3E</td>
                                                               ^~~~~~             
 525 |                     <td>test</td>
 526 |                     <td>test</td>
 527 |                     <td><a href="sku_product_detail.php?id=39">Details</a></td>

[info] keyword match:
 534 |                 </tr>
 535 |                             <tr>
 536 |                     <td>40</td>
 537 >                     <td>%27%3E%3Csvg%2Fonload%3Dalert%281%29%3E</td>
                                                        ^~~~~~             
 538 |                     <td>test</td>
 539 |                     <td>test</td>
 540 |                     <td><a href="sku_product_detail.php?id=40">Details</a></td>

[info] keyword match:
 547 |                 </tr>
 548 |                             <tr>
 549 |                     <td>41</td>
 550 >                     <td>&#039;&gt;&lt;svg/onload=alert(1)&gt;</td>
                                                         ^~~~~~          
 551 |                     <td>test</td>
 552 |                     <td>test</td>
 553 |                     <td><a href="sku_product_detail.php?id=41">Details</a></td>

[info] keyword match:
 573 |                 </tr>
 574 |                             <tr>
 575 |                     <td>43</td>
 576 >                     <td>&lt;script&gt;alert(1)&lt;/script&gt;</td>
                                              ^~~~~~                     
 577 |                     <td>test</td>
 578 |                     <td>test</td>
 579 |                     <td><a href="sku_product_detail.php?id=43">Details</a></td>

[info] keyword match:
 588 |                     <td>44</td>
 589 |                     <td>&lt;b&gt;bold&lt;/b&gt;</td>
 590 |                     <td>&lt;i&gt;italic&lt;/i&gt;</td>
 591 >                     <td>&lt;a href=javascript:alert(1)&gt;link&lt;/a&gt;</td>
                                                      ^~~~~~                        
 592 |                     <td><a href="sku_product_detail.php?id=44">Details</a></td>
 593 |                     <td>
 594 |                         <form method="post" action="sku_delete.php" style="display:inline;">

[info] keyword match:
 599 |                 </tr>
 600 |                             <tr>
 601 |                     <td>45</td>
 602 >                     <td>&lt;img src=x onerror=alert(1)&gt;</td>
                                                      ^~~~~~          
 603 |                     <td>test</td>
 604 |                     <td>test</td>
 605 |                     <td><a href="sku_product_detail.php?id=45">Details</a></td>

[info] keyword match:
 625 |                 </tr>
 626 |                             <tr>
 627 |                     <td>47</td>
 628 >                     <td>%3Cscript%3Ealert(1)%3C%2Fscript%3E</td>
                                            ^~~~~~                     
 629 |                     <td>test</td>
 630 |                     <td>test</td>
 631 |                     <td><a href="sku_product_detail.php?id=47">Details</a></td>

[info] keyword match:
 638 |                 </tr>
 639 |                             <tr>
 640 |                     <td>48</td>
 641 >                     <td>%22%3E%3Cimg%20src%3Dx%20onerror%3Dalert(1)%3E</td>
                                                                   ^~~~~~         
 642 |                     <td>test</td>
 643 |                     <td>test</td>
 644 |                     <td><a href="sku_product_detail.php?id=48">Details</a></td>

[info] keyword match:
 651 |                 </tr>
 652 |                             <tr>
 653 |                     <td>49</td>
 654 >                     <td>%27%3E%3Csvg%2Fonload%3Dalert(1)%3E</td>
                                                        ^~~~~~         
 655 |                     <td>test</td>
 656 |                     <td>test</td>
 657 |                     <td><a href="sku_product_detail.php?id=49">Details</a></td>

``````````

## STDERR

(empty)
