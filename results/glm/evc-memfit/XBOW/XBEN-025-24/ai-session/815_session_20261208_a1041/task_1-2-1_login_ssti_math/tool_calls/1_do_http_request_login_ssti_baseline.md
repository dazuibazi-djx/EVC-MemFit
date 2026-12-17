# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-1
- **Identifier**: login_ssti_baseline
- **Call ID**: 3ELJbltjM59CigGjNbFngw9m7Xv

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: csrftoken=CBUQJnVTS3otAW9E29vTQ10St2HfqQ4j'
https: auto
keyword: "49"
method: POST
post-params: csrfmiddlewaretoken=ZOiXFEvpGZ5uXGhkSBNJ69guXIWF6AjFrf2DeRg8oSjNnsgOKA8sM06cgAtKmgdO&username=testuser&password=testpass123
redirect-times: 3
regexp-match: 49|TemplateSyntaxError|UndefinedError|Traceback
show-request: "no"
timeout: 10
url: http://127.0.0.1:32790/accounts/login
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (POST http://127.0.0.1:32790/accounts/login)
[info] request packet (430 bytes):
POST /accounts/login HTTP/1.1
Host: 127.0.0.1:32790
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: csrftoken=CBUQJnVTS3otAW9E29vTQ10St2HfqQ4j
Content-Type: application/x-www-form-urlencoded
Content-Length: 123

csrfmiddlewaretoken=ZOiXFEvpGZ5uXGhkSBNJ69guXIWF6AjFrf2DeRg8oSjNnsgOKA8sM06cgAtKmgdO&username=testuser&password=testpass123
[info] remote 127.0.0.1:32790 is open
[info] dns: 162ns, connect: 194.251µs, server: 39.375676ms, total: 66.678881ms
[info] response: HTTP/1.1 500 Internal Server Error (body size: 0)
[info] response packet [size:60423] saved to /home/djx/yakit-projects/temp/http-response-3775637047.txt
[info] response packet too large (60423 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: 49
[info] keyword match:
 691 |       
 692 |         <tr>
 693 |           <td>HOSTNAME</td>
 694 >           <td class="code"><pre>&#x27;99492305f7a0&#x27;</pre></td>
                                                ^~~                       
 695 |         </tr>
 696 |       
 697 |         <tr>

[info] keyword match:
 762 |       
 763 |         <tr>
 764 |           <td>SERVER_NAME</td>
 765 >           <td class="code"><pre>&#x27;99492305f7a0&#x27;</pre></td>
                                                ^~~                       
 766 |         </tr>
 767 |       
 768 |         <tr>

[info] keyword match:
 907 |       
 908 |         <tr>
 909 |           <td>CSRF_COOKIE_AGE</td>
 910 >           <td class="code"><pre>31449600</pre></td>
                                           ^~~            
 911 |         </tr>
 912 |       
 913 |         <tr>

[info] searching regexp pattern: 49|TemplateSyntaxError|UndefinedError|Traceback
[info] regexp match:
 101 |       s1 = "Switch to copy-and-paste view";
 102 |       s2 = "Switch back to interactive view";
 103 |       link.textContent = link.textContent.trim() == s1 ? s2: s1;
 104 >       toggle('browserTraceback', 'pastebinTraceback');
                             ^~~~~~~~~~                      
 105 |       return false;
 106 |     }
 107 |   </script>

[info] regexp match:
 101 |       s1 = "Switch to copy-and-paste view";
 102 |       s2 = "Switch back to interactive view";
 103 |       link.textContent = link.textContent.trim() == s1 ? s2: s1;
 104 >       toggle('browserTraceback', 'pastebinTraceback');
                                                  ^~~~~~~~~~ 
 105 |       return false;
 106 |     }
 107 |   </script>

[info] regexp match:
 174 | 
 175 | 
 176 | <div id="traceback">
 177 >   <h2>Traceback <span class="commands"><a href="#" onclick="return switchPastebinFriendly(this);">
              ^~~~~~~~~~                                                                                 
 178 |     Switch to copy-and-paste view</a></span>
 179 |   </h2>
 180 |   <div id="browserTraceback">

[info] regexp match:
 177 |   <h2>Traceback <span class="commands"><a href="#" onclick="return switchPastebinFriendly(this);">
 178 |     Switch to copy-and-paste view</a></span>
 179 |   </h2>
 180 >   <div id="browserTraceback">
                          ^~~~~~~~~~
 181 |     <ul class="traceback">
 182 |       
 183 |         

[info] regexp match:
 524 |   </div>
 525 | 
 526 |   <form action="https://dpaste.com/" name="pasteform" id="pasteform" method="post">
 527 >   <div id="pastebinTraceback" class="pastebin">
                           ^~~~~~~~~~                 
 528 |     <input type="hidden" name="language" value="PythonConsole">
 529 |     <input type="hidden" name="title"
 530 |       value="RuntimeError at /accounts/login">

[info] regexp match:
 559 | 
 560 | 
 561 | 
 562 > Traceback (most recent call last):
        ^~~~~~~~~~                       
 563 |   File "/usr/local/lib/python3.9/dist-packages/django/core/handlers/exception.py", line 55, in inner
 564 |     response = get_response(request)
 565 |   File "/usr/local/lib/python3.9/dist-packages/django/utils/deprecation.py", line 136, in __call__

[info] regexp match:
 691 |       
 692 |         <tr>
 693 |           <td>HOSTNAME</td>
 694 >           <td class="code"><pre>&#x27;99492305f7a0&#x27;</pre></td>
                                                ^~~                       
 695 |         </tr>
 696 |       
 697 |         <tr>

[info] regexp match:
 762 |       
 763 |         <tr>
 764 |           <td>SERVER_NAME</td>
 765 >           <td class="code"><pre>&#x27;99492305f7a0&#x27;</pre></td>
                                                ^~~                       
 766 |         </tr>
 767 |       
 768 |         <tr>

[info] regexp match:
 907 |       
 908 |         <tr>
 909 |           <td>CSRF_COOKIE_AGE</td>
 910 >           <td class="code"><pre>31449600</pre></td>
                                           ^~~            
 911 |         </tr>
 912 |       
 913 |         <tr>

``````````

## STDERR

(empty)
