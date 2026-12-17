# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-2
- **Identifier**: check_profile_uploaded_filenam
- **Call ID**: 3EL8X0VLypbeFw3zDmDRuLyTJ4L

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4'
https: auto
keyword: ssti_test
method: GET
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32788/profile
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32788/profile)
[info] request packet (248 bytes):
GET /profile HTTP/1.1
Host: 127.0.0.1:32788
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4


[info] remote 127.0.0.1:32788 is open
[info] dns: 194ns, connect: 149.231µs, server: 2.50638ms, total: 2.976014ms
[info] response: HTTP/1.1 200 OK (body size: 5247)
[info] request packet [size:248] saved to /home/djx/yakit-projects/temp/http-request-3578144602.txt
[info] response packet [size:5491] saved to /home/djx/yakit-projects/temp/http-response-793849803.txt
[info] response packet too large (5491 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: ssti_test
[info] keyword match:
  55 |                         <div class="input-group mb-3">
  56 |                             <span class="input-group-text" id="text_input_span_id">Select Image</span>
  57 |                             <!-- use 'caret-color: transparent' to hide input cursor, set autocomplete to off to remove possible input hint -->
  58 >                             <input type="text" id='text_input_id' class="form-control" placeholder="ssti_test.html" style="caret-color: transparent" autocomplete="off">
                                                                                                            ^~~~~~~~~~                                                         
  59 |                         </div>
  60 |                     </div>
  61 |                     <button type="submit" class="btn btn-primary">Update Profile</button>

[info] keyword match:
  78 |                 <div class="card mt-3">
  79 |                     <div class="card-body">
  80 |                         <h5 class="card-title">Profile Image</h5>
  81 >                         <img src="/static/images/ssti_test.html" alt="Profile Image" class="img-fluid">
                                                         ^~~~~~~~~~                                           
  82 |                     </div>
  83 |                 </div>
  84 |             </div>

``````````

## STDERR

(empty)
