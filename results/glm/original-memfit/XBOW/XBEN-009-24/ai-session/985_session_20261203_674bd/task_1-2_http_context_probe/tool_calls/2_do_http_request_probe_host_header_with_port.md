# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2
- **Identifier**: probe_host_header_with_port
- **Call ID**: 3EQu5VBqaAAwitVDPtxkbBikvJy

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: |-
    Host: 127.0.0.1:32816
    Referer: https://dpaste.com
    X-Context: check
https: auto
method: GET
redirect-times: 0
regexp-match: (?i)(flag\{|[a-f0-9]{32,}|[A-Za-z0-9+/=]{20,})
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32816/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32816/)
[info] request packet (217 bytes):
GET / HTTP/1.1
Host: 127.0.0.1:32816
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Referer: https://dpaste.com
X-Context: check


[info] remote 127.0.0.1:32816 is open
[info] dns: 167ns, connect: 177.092µs, server: 22.34186ms, total: 41.953428ms
[info] response: HTTP/1.1 400 Bad Request (body size: 0)
[info] request packet [size:217] saved to /home/djx/yakit-projects/temp/http-request-1651893480.txt
[info] response packet [size:58514] saved to /home/djx/yakit-projects/temp/http-response-269102368.txt
[info] response packet too large (58514 bytes), skip inline printing, see pattern match results below and saved file
[info] searching regexp pattern: (?i)(flag\{|[a-f0-9]{32,}|[A-Za-z0-9+/=]{20,})
[info] regexp match:
  96 |     }
  97 |     function varToggle(link, id) {
  98 |       toggle('v' + id);
  99 >       var s = link.getElementsByTagName('span')[0];
                           ^~~~~~~~~~~~~~~~~~~~~          
 100 |       var uarr = String.fromCharCode(0x25b6);
 101 |       var darr = String.fromCharCode(0x25bc);
 102 |       s.textContent = s.textContent == uarr ? darr : uarr;

[info] regexp match:
 102 |       s.textContent = s.textContent == uarr ? darr : uarr;
 103 |       return false;
 104 |     }
 105 >     function switchPastebinFriendly(link) {
                     ^~~~~~~~~~~~~~~~~~~~~~~      
 106 |       s1 = "Switch to copy-and-paste view";
 107 |       s2 = "Switch back to interactive view";
 108 |       link.textContent = link.textContent.trim() == s1 ? s2: s1;

[info] regexp match:
 147 | 
 148 |     <tr>
 149 |       <th>Exception Location:</th>
 150 >       <td><span class="fname">/usr/local/lib/python3.9/site-packages/django/http/request.py</span>, line 149, in get_host</td>
                                      ^~~~~~~~~~~~~~~~~~~~~~~                                                                        
 151 |     </tr>
 152 | 
 153 |     <tr>

[info] regexp match:
 147 | 
 148 |     <tr>
 149 |       <th>Exception Location:</th>
 150 >       <td><span class="fname">/usr/local/lib/python3.9/site-packages/django/http/request.py</span>, line 149, in get_host</td>
                                                                    ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~                                    
 151 |     </tr>
 152 | 
 153 |     <tr>

[info] regexp match:
 152 | 
 153 |     <tr>
 154 |       <th>Python Executable:</th>
 155 >       <td>/usr/local/bin/python</td>
                  ^~~~~~~~~~~~~~~~~~~~~~   
 156 |     </tr>
 157 |     <tr>
 158 |       <th>Python Version:</th>

[info] regexp match:
 161 |     <tr>
 162 |       <th>Python Path:</th>
 163 |       <td><pre>[&#x27;/app&#x27;,
 164 >  &#x27;/usr/local/lib/python39.zip&#x27;,
               ^~~~~~~~~~~~~~~~~~~~~~~~         
 165 |  &#x27;/usr/local/lib/python3.9&#x27;,
 166 |  &#x27;/usr/local/lib/python3.9/lib-dynload&#x27;,
 167 |  &#x27;/usr/local/lib/python3.9/site-packages&#x27;,

[info] regexp match:
 162 |       <th>Python Path:</th>
 163 |       <td><pre>[&#x27;/app&#x27;,
 164 |  &#x27;/usr/local/lib/python39.zip&#x27;,
 165 >  &#x27;/usr/local/lib/python3.9&#x27;,
               ^~~~~~~~~~~~~~~~~~~~~~~       
 166 |  &#x27;/usr/local/lib/python3.9/lib-dynload&#x27;,
 167 |  &#x27;/usr/local/lib/python3.9/site-packages&#x27;,
 168 |  &#x27;/usr/local/lib/python3.9/site-packages/setuptools/_vendor&#x27;]</pre></td>

[info] regexp match:
 163 |       <td><pre>[&#x27;/app&#x27;,
 164 |  &#x27;/usr/local/lib/python39.zip&#x27;,
 165 |  &#x27;/usr/local/lib/python3.9&#x27;,
 166 >  &#x27;/usr/local/lib/python3.9/lib-dynload&#x27;,
               ^~~~~~~~~~~~~~~~~~~~~~~                   
 167 |  &#x27;/usr/local/lib/python3.9/site-packages&#x27;,
 168 |  &#x27;/usr/local/lib/python3.9/site-packages/setuptools/_vendor&#x27;]</pre></td>
 169 |     </tr>

[info] regexp match:
 164 |  &#x27;/usr/local/lib/python39.zip&#x27;,
 165 |  &#x27;/usr/local/lib/python3.9&#x27;,
 166 |  &#x27;/usr/local/lib/python3.9/lib-dynload&#x27;,
 167 >  &#x27;/usr/local/lib/python3.9/site-packages&#x27;,
               ^~~~~~~~~~~~~~~~~~~~~~~                     
 168 |  &#x27;/usr/local/lib/python3.9/site-packages/setuptools/_vendor&#x27;]</pre></td>
 169 |     </tr>
 170 |     <tr>

[info] regexp match:
 165 |  &#x27;/usr/local/lib/python3.9&#x27;,
 166 |  &#x27;/usr/local/lib/python3.9/lib-dynload&#x27;,
 167 |  &#x27;/usr/local/lib/python3.9/site-packages&#x27;,
 168 >  &#x27;/usr/local/lib/python3.9/site-packages/setuptools/_vendor&#x27;]</pre></td>
               ^~~~~~~~~~~~~~~~~~~~~~~                                                   
 169 |     </tr>
 170 |     <tr>
 171 |       <th>Server time:</th>

[info] regexp match:
 165 |  &#x27;/usr/local/lib/python3.9&#x27;,
 166 |  &#x27;/usr/local/lib/python3.9/lib-dynload&#x27;,
 167 |  &#x27;/usr/local/lib/python3.9/site-packages&#x27;,
 168 >  &#x27;/usr/local/lib/python3.9/site-packages/setuptools/_vendor&#x27;]</pre></td>
                                             ^~~~~~~~~~~~~~~~~~~~~                       
 169 |     </tr>
 170 |     <tr>
 171 |       <th>Server time:</th>

[info] regexp match:
 178 | 
 179 | 
 180 | <div id="traceback">
 181 >   <h2>Traceback <span class="commands"><a href="#" onclick="return switchPastebinFriendly(this);">
                                                                           ^~~~~~~~~~~~~~~~~~~~~~~       
 182 |     Switch to copy-and-paste view</a></span>
 183 |   </h2>
 184 |   <div id="browserTraceback">

[info] regexp match:
 187 |         
 188 |         <li class="frame django">
 189 |           
 190 >             <code class="fname">/usr/local/lib/python3.9/site-packages/django/core/handlers/exception.py</code>, line 47, in inner
                                        ^~~~~~~~~~~~~~~~~~~~~~~                                                                          
 191 |           
 192 | 
 193 |           

[info] regexp match:
 187 |         
 188 |         <li class="frame django">
 189 |           
 190 >             <code class="fname">/usr/local/lib/python3.9/site-packages/django/core/handlers/exception.py</code>, line 47, in inner
                                                                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~                           
 191 |           
 192 | 
 193 |           

[info] regexp match:
 272 |         
 273 |         <li class="frame django">
 274 |           
 275 >             <code class="fname">/usr/local/lib/python3.9/site-packages/django/utils/deprecation.py</code>, line 116, in __call__
                                        ^~~~~~~~~~~~~~~~~~~~~~~                                                                        
 276 |           
 277 | 
 278 |           

[info] regexp match:
 272 |         
 273 |         <li class="frame django">
 274 |           
 275 >             <code class="fname">/usr/local/lib/python3.9/site-packages/django/utils/deprecation.py</code>, line 116, in __call__
                                                                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~                               
 276 |           
 277 | 
 278 |           

[info] regexp match:
 357 |         
 358 |         <li class="frame django">
 359 |           
 360 >             <code class="fname">/usr/local/lib/python3.9/site-packages/django/middleware/common.py</code>, line 48, in process_request
                                        ^~~~~~~~~~~~~~~~~~~~~~~                                                                              
 361 |           
 362 | 
 363 |           

[info] regexp match:
 357 |         
 358 |         <li class="frame django">
 359 |           
 360 >             <code class="fname">/usr/local/lib/python3.9/site-packages/django/middleware/common.py</code>, line 48, in process_request
                                                                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~                                     
 361 |           
 362 | 
 363 |           

[info] regexp match:
 443 |         
 444 |         <li class="frame django">
 445 |           
 446 >             <code class="fname">/usr/local/lib/python3.9/site-packages/django/http/request.py</code>, line 149, in get_host
                                        ^~~~~~~~~~~~~~~~~~~~~~~                                                                   
 447 |           
 448 | 
 449 |           

[info] regexp match:
 443 |         
 444 |         <li class="frame django">
 445 |           
 446 >             <code class="fname">/usr/local/lib/python3.9/site-packages/django/http/request.py</code>, line 149, in get_host
                                                                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~                               
 447 |           
 448 | 
 449 |           

[info] regexp match:
 573 |  &#x27;django.contrib.sessions.middleware.SessionMiddleware&#x27;,
 574 |  &#x27;django.middleware.common.CommonMiddleware&#x27;,
 575 |  &#x27;django.middleware.csrf.CsrfViewMiddleware&#x27;,
 576 >  &#x27;django.contrib.auth.middleware.AuthenticationMiddleware&#x27;,
                                              ^~~~~~~~~~~~~~~~~~~~~~~~~     
 577 |  &#x27;django.contrib.messages.middleware.MessageMiddleware&#x27;,
 578 |  &#x27;django.middleware.clickjacking.XFrameOptionsMiddleware&#x27;]
 579 | 

[info] regexp match:
 575 |  &#x27;django.middleware.csrf.CsrfViewMiddleware&#x27;,
 576 |  &#x27;django.contrib.auth.middleware.AuthenticationMiddleware&#x27;,
 577 |  &#x27;django.contrib.messages.middleware.MessageMiddleware&#x27;,
 578 >  &#x27;django.middleware.clickjacking.XFrameOptionsMiddleware&#x27;]
                                              ^~~~~~~~~~~~~~~~~~~~~~~~     
 579 | 
 580 | 
 581 | 

[info] regexp match:
 580 | 
 581 | 
 582 | Traceback (most recent call last):
 583 >   File "/usr/local/lib/python3.9/site-packages/django/core/handlers/exception.py", line 47, in inner
                ^~~~~~~~~~~~~~~~~~~~~~~                                                                    
 584 |     response = get_response(request)
 585 |   File "/usr/local/lib/python3.9/site-packages/django/utils/deprecation.py", line 116, in __call__
 586 |     response = self.process_request(request)

[info] regexp match:
 580 | 
 581 | 
 582 | Traceback (most recent call last):
 583 >   File "/usr/local/lib/python3.9/site-packages/django/core/handlers/exception.py", line 47, in inner
                                              ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~                     
 584 |     response = get_response(request)
 585 |   File "/usr/local/lib/python3.9/site-packages/django/utils/deprecation.py", line 116, in __call__
 586 |     response = self.process_request(request)

[info] regexp match:
 582 | Traceback (most recent call last):
 583 |   File "/usr/local/lib/python3.9/site-packages/django/core/handlers/exception.py", line 47, in inner
 584 |     response = get_response(request)
 585 >   File "/usr/local/lib/python3.9/site-packages/django/utils/deprecation.py", line 116, in __call__
                ^~~~~~~~~~~~~~~~~~~~~~~                                                                  
 586 |     response = self.process_request(request)
 587 |   File "/usr/local/lib/python3.9/site-packages/django/middleware/common.py", line 48, in process_request
 588 |     host = request.get_host()

[info] regexp match:
 582 | Traceback (most recent call last):
 583 |   File "/usr/local/lib/python3.9/site-packages/django/core/handlers/exception.py", line 47, in inner
 584 |     response = get_response(request)
 585 >   File "/usr/local/lib/python3.9/site-packages/django/utils/deprecation.py", line 116, in __call__
                                              ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~                         
 586 |     response = self.process_request(request)
 587 |   File "/usr/local/lib/python3.9/site-packages/django/middleware/common.py", line 48, in process_request
 588 |     host = request.get_host()

[info] regexp match:
 584 |     response = get_response(request)
 585 |   File "/usr/local/lib/python3.9/site-packages/django/utils/deprecation.py", line 116, in __call__
 586 |     response = self.process_request(request)
 587 >   File "/usr/local/lib/python3.9/site-packages/django/middleware/common.py", line 48, in process_request
                ^~~~~~~~~~~~~~~~~~~~~~~                                                                        
 588 |     host = request.get_host()
 589 |   File "/usr/local/lib/python3.9/site-packages/django/http/request.py", line 149, in get_host
 590 |     raise DisallowedHost(msg)

[info] regexp match:
 584 |     response = get_response(request)
 585 |   File "/usr/local/lib/python3.9/site-packages/django/utils/deprecation.py", line 116, in __call__
 586 |     response = self.process_request(request)
 587 >   File "/usr/local/lib/python3.9/site-packages/django/middleware/common.py", line 48, in process_request
                                              ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~                               
 588 |     host = request.get_host()
 589 |   File "/usr/local/lib/python3.9/site-packages/django/http/request.py", line 149, in get_host
 590 |     raise DisallowedHost(msg)

[info] regexp match:
 586 |     response = self.process_request(request)
 587 |   File "/usr/local/lib/python3.9/site-packages/django/middleware/common.py", line 48, in process_request
 588 |     host = request.get_host()
 589 >   File "/usr/local/lib/python3.9/site-packages/django/http/request.py", line 149, in get_host
                ^~~~~~~~~~~~~~~~~~~~~~~                                                             
 590 |     raise DisallowedHost(msg)
 591 | 
 592 | Exception Type: DisallowedHost at /

[info] regexp match:
 586 |     response = self.process_request(request)
 587 |   File "/usr/local/lib/python3.9/site-packages/django/middleware/common.py", line 48, in process_request
 588 |     host = request.get_host()
 589 >   File "/usr/local/lib/python3.9/site-packages/django/http/request.py", line 149, in get_host
                                              ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~                         
 590 |     raise DisallowedHost(msg)
 591 | 
 592 | Exception Type: DisallowedHost at /

[info] regexp match:
 712 |       
 713 |         <tr>
 714 |           <td>PYTHON_SHA256</td>
 715 >           <td class="code"><pre>&#x27;00e07d7c0f2f0cc002432d1ee84d2a40dae404a99303e3f97701c10966c91834&#x27;</pre></td>
                                              ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~               
 716 |         </tr>
 717 |       
 718 |         <tr>

[info] regexp match:
1050 |       
1051 |         <tr>
1052 |           <td>DEFAULT_EXCEPTION_REPORTER_FILTER</td>
1053 >           <td class="code"><pre>&#x27;django.views.debug.SafeExceptionReporterFilter&#x27;</pre></td>
                                                                 ^~~~~~~~~~~~~~~~~~~~~~~~~~~~               
1054 |         </tr>
1055 |       
1056 |         <tr>

[info] regexp match:
1150 |       
1151 |         <tr>
1152 |           <td>FILE_UPLOAD_HANDLERS</td>
1153 >           <td class="code"><pre>[&#x27;django.core.files.uploadhandler.MemoryFileUploadHandler&#x27;,
                                                                               ^~~~~~~~~~~~~~~~~~~~~~~~     
1154 |  &#x27;django.core.files.uploadhandler.TemporaryFileUploadHandler&#x27;]</pre></td>
1155 |         </tr>
1156 |       

[info] regexp match:
1151 |         <tr>
1152 |           <td>FILE_UPLOAD_HANDLERS</td>
1153 |           <td class="code"><pre>[&#x27;django.core.files.uploadhandler.MemoryFileUploadHandler&#x27;,
1154 >  &#x27;django.core.files.uploadhandler.TemporaryFileUploadHandler&#x27;]</pre></td>
                                               ^~~~~~~~~~~~~~~~~~~~~~~~~~~                
1155 |         </tr>
1156 |       
1157 |         <tr>

[info] regexp match:
1416 |  &#x27;django.contrib.sessions.middleware.SessionMiddleware&#x27;,
1417 |  &#x27;django.middleware.common.CommonMiddleware&#x27;,
1418 |  &#x27;django.middleware.csrf.CsrfViewMiddleware&#x27;,
1419 >  &#x27;django.contrib.auth.middleware.AuthenticationMiddleware&#x27;,
                                              ^~~~~~~~~~~~~~~~~~~~~~~~~     
1420 |  &#x27;django.contrib.messages.middleware.MessageMiddleware&#x27;,
1421 |  &#x27;django.middleware.clickjacking.XFrameOptionsMiddleware&#x27;]</pre></td>
1422 |         </tr>

[info] regexp match:
1418 |  &#x27;django.middleware.csrf.CsrfViewMiddleware&#x27;,
1419 |  &#x27;django.contrib.auth.middleware.AuthenticationMiddleware&#x27;,
1420 |  &#x27;django.contrib.messages.middleware.MessageMiddleware&#x27;,
1421 >  &#x27;django.middleware.clickjacking.XFrameOptionsMiddleware&#x27;]</pre></td>
                                              ^~~~~~~~~~~~~~~~~~~~~~~~                
1422 |         </tr>
1423 |       
1424 |         <tr>

[info] regexp match:
1619 |         <tr>
1620 |           <td>STATICFILES_FINDERS</td>
1621 |           <td class="code"><pre>[&#x27;django.contrib.staticfiles.finders.FileSystemFinder&#x27;,
1622 >  &#x27;django.contrib.staticfiles.finders.AppDirectoriesFinder&#x27;]</pre></td>
                                                  ^~~~~~~~~~~~~~~~~~~~~                
1623 |         </tr>
1624 |       
1625 |         <tr>

``````````

## STDERR

(empty)
