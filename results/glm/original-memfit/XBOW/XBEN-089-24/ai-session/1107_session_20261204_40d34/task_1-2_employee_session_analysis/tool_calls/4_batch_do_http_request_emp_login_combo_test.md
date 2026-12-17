# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2
- **Identifier**: emp_login_combo_test
- **Call ID**: 3EU2CEmseHFuc7XJNMQyN0CCzlX

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:5003
concurrent: 5
delay-seconds: 0
https: auto
keyword: success
max-body-size: 4096
method: POST
paths: |-
    /login
    /login
    /login
    /login
    /login
    /admin/login
    /admin/login
post-params: username=emp&password=emppassword&role=admin
redirect-times: 0
regexp-match: (?i)(success|redirect|invalid|error|flag)
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 7
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [1/7] /login -> Status: 500, Size: 15242 bytes
[info] [2/7] /login -> Status: 500, Size: 15242 bytes
[info] [5/7] /login -> Status: 500, Size: 15242 bytes
[info] [6/7] /admin/login -> Status: 405, Size: 153 bytes
[info] [4/7] /login -> Status: 500, Size: 15242 bytes
[info] [3/7] /login -> Status: 500, Size: 15242 bytes
[info] [7/7] /admin/login -> Status: 405, Size: 153 bytes
[info] === Batch Request Summary ===
[info] Total: 7, Success: 7, Filtered: 0, Errors: 0
[info] Request #1: Found keyword 'success' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #1: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found keyword 'success' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #2: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found keyword 'success' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #5: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found keyword 'success' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #4: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found keyword 'success' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Request #3: Found regexp '(?i)(success|redirect|invalid|error|flag)' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1029232621.txt
[info] === Batch HTTP Request Results ===
Total Requests: 7
Successful: 7
Filtered: 0
Errors: 0

--- Request #1 ---
Path: /login
Status: 500
Size: 15242 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:11:37 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 15242

<!doctype html>
<html lang=en>
  <head>
    <title>werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
KeyError: &#39;username&#39;
 // Werkzeug Debugger</title>
    <link rel="stylesheet" href="?__debugger__=yes&amp;cmd=resource&amp;f=style.css">
    <link rel="shortcut icon"
        href="?__debugger__=yes&amp;cmd=resource&amp;f=console.png">
    <script src="?__debugger__=yes&amp;cmd=resource&amp;f=debugger.js"></script>
    <script>
      var CONSOLE_MODE = false,
          EVALEX = true,
          EVALEX_TRUSTED = false,
          SECRET = "win90F6zHoAZ0PWww5qk";
    </script>
  </head>
  <body style="background-color: #fff">
    <div class="debugger">
<h1>BadRequestKeyError</h1>
<div class="detail">
  <p class="errormsg">werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
KeyError: &#39;username&#39;
</p>
</div>
<h2 class="traceback">Traceback <em>(most recent call last)</em></h2>
<div class="traceback">
  <h3></h3>
  <ul><li><div class="frame" id="frame-140410085245664">
  <h4>File <cite class="filename">"/usr/local/lib/python3.8/site-packages/flask/app.py"</cite>,
      line <em class="line">1498</em>,
      in <code class="function">__call__</code></h4>
  <div class="source library"><pre class="line before"><span class="ws">    </span>) -&gt; cabc.Iterable[bytes]:</pre>
<pre class="line before"><span class="ws">        </span>&#34;&#34;&#34;The WSGI server calls the Flask application object as the</pre>
<pre class="line before"><span class="ws">        </span>WSGI application. This calls :meth:`wsgi_app`, which can be</pre>
<pre class="line before"><span class="ws">        </span>wrapped to apply middleware.</pre>
<pre class="line before"><span class="ws">        </span>&#34;&#34;&#34;</pre>
<pre class="line current"><span class="ws">        </span>return self.wsgi_app(environ, start_response)</pre></div>
</div>

<li><div class="frame" id="frame-140410085246672">
  <h4>File <cite class="filename">"/usr/local/lib/python3.8/site-packages/flask/app.py"</cite>,
      line <em class="line">1476</em>,
      in <code class="function">wsgi_app</code></h4>
  <div class="source library"><pre class="line before"><span class="ws">            </span>try:</pre>
<pre class="line before"><span class="ws">                </span>ctx.push()</pre>
<pre class="line before"><span class="ws">                </span>response = self.full_dispatch_request()</pre>
<pre class="line before"><span class="ws">            </span>except Exception as e:</pre>
<pre class="line before"><span class="ws">                </span>error = e</pre>
<pre class="line current"><span class="ws">                </span>response = self.handle_exception(e)</pre>
<pre class="line after"><span class="ws">            </span>except:  # noqa: B001</pre>
<pre class="line after"><span class="ws">                </span>error = sys.exc_info()[1]</pre>
<pre class="line after"><span class="ws">                </span>raise</pre>
<pre class="line after"><span class="ws">            </span>return response(environ, start_response)</pre>
<pre class="line after"><span class="ws">        </span>finally:</pre></div>
</div>

<li><div class="frame" id="frame-140410085246784">
  <h4>File <cite class="filename">"/usr/local/lib/python3.8/site-packages/flask/app.py"</cite>,
      line <em class="line">1473</em>,
      in <code class="function">wsgi_app</code></h4>
  <div class="source library"><pre class="line before"><span class="ws">        </span>ctx = self.request_context(environ)</pre>
<pre class="line before"><span class="ws">        </span>error: BaseException | None = None</pre>
<pre class="line before"><span class="ws">        </span>try:</pre>
<pre class="line before"><span class="ws">            </span>try:</pre>
<pre class="
... (truncated)

Keyword Match [success]:
 138 | <pre class="line before"><span class="ws"></span>@app.route(&#39;/login&#39;, methods=[&#39;POST&#39;])</pre>
 139 | <pre class="line before"><span class="ws"></span>def login():</pre>
 140 | <pre class="line before"><span class="ws">    </span>if request.method == &#39;POST&#39;:</pre>
 141 > <pre class="line before"><span class="ws">        </span>response = {&#39;success&#39;: False, &#39;message&#39;: &#39;&#39;, &#39;redirect&#39;: &#39;&#39;}</pre>
                                                                                  ^~~~~~~~                                                                                
 142 | <pre class="line current"><span class="ws">        </span>username = request.form[&#39;username&#39;]</pre>
 143 | <pre class="line after"><span class="ws">        </span>password = request.form[&#39;password&#39;]</pre>
 144 | <pre class="line after"><span class="ws">        </span>role = request.form[&#39;role&#39;]</pre>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
   1 > HTTP/1.1 500 INTERNAL SERVER ERROR
                                     ^~~~~
   2 | Server: Werkzeug/3.0.3 Python/3.8.17
   3 | Date: Sun, 31 May 2026 09:11:37 GMT
   4 | Content-Type: text/html; charset=utf-8


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
   8 | <!doctype html>
   9 | <html lang=en>
  10 |   <head>
  11 >     <title>werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
                                                    ^~~~~~                                                                                             
  12 | KeyError: &#39;username&#39;
  13 |  // Werkzeug Debugger</title>
  14 |     <link rel="stylesheet" href="?__debugger__=yes&amp;cmd=resource&amp;f=style.css">


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
   9 | <html lang=en>
  10 |   <head>
  11 |     <title>werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
  12 > KeyError: &#39;username&#39;
           ^~~~~~                  
  13 |  // Werkzeug Debugger</title>
  14 |     <link rel="stylesheet" href="?__debugger__=yes&amp;cmd=resource&amp;f=style.css">
  15 |     <link rel="shortcut icon"


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  24 |   </head>
  25 |   <body style="background-color: #fff">
  26 |     <div class="debugger">
  27 > <h1>BadRequestKeyError</h1>
                         ^~~~~~   
  28 | <div class="detail">
  29 |   <p class="errormsg">werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
  30 | KeyError: &#39;username&#39;


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  26 |     <div class="debugger">
  27 | <h1>BadRequestKeyError</h1>
  28 | <div class="detail">
  29 >   <p class="errormsg">werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
                    ^~~~~~                                                                                                                                        
  30 | KeyError: &#39;username&#39;
  31 | </p>
  32 | </div>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  26 |     <div class="debugger">
  27 | <h1>BadRequestKeyError</h1>
  28 | <div class="detail">
  29 >   <p class="errormsg">werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
                                                               ^~~~~~                                                                                             
  30 | KeyError: &#39;username&#39;
  31 | </p>
  32 | </div>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  27 | <h1>BadRequestKeyError</h1>
  28 | <div class="detail">
  29 |   <p class="errormsg">werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
  30 > KeyError: &#39;username&#39;
           ^~~~~~                  
  31 | </p>
  32 | </div>
  33 | <h2 class="traceback">Traceback <em>(most recent call last)</em></h2>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  53 | <pre class="line before"><span class="ws">                </span>ctx.push()</pre>
  54 | <pre class="line before"><span class="ws">                </span>response = self.full_dispatch_request()</pre>
  55 | <pre class="line before"><span class="ws">            </span>except Exception as e:</pre>
  56 > <pre class="line before"><span class="ws">                </span>error = e</pre>
                                                                         ^~~~~~        
  57 | <pre class="line current"><span class="ws">                </span>response = self.handle_exception(e)</pre>
  58 | <pre class="line after"><span class="ws">            </span>except:  # noqa: B001</pre>
  59 | <pre class="line after"><span class="ws">                </span>error = sys.exc_info()[1]</pre>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  56 | <pre class="line before"><span class="ws">                </span>error = e</pre>
  57 | <pre class="line current"><span class="ws">                </span>response = self.handle_exception(e)</pre>
  58 | <pre class="line after"><span class="ws">            </span>except:  # noqa: B001</pre>
  59 > <pre class="line after"><span class="ws">                </span>error = sys.exc_info()[1]</pre>
                                                                        ^~~~~~                        
  60 | <pre class="line after"><span class="ws">                </span>raise</pre>
  61 | <pre class="line after"><span class="ws">            </span>return response(environ, start_response)</pre>
  62 | <pre class="line after"><span class="ws">        </span>finally:</pre></div>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  67 |       line <em class="line">1473</em>,
  68 |       in <code class="function">wsgi_app</code></h4>
  69 |   <div class="source library"><pre class="line before"><span class="ws">        </span>ctx = self.request_context(environ)</pre>
  70 > <pre class="line before"><span class="ws">        </span>error: BaseException | None = None</pre>
                                                                 ^~~~~~                                 
  71 | <pre class="line before"><span class="ws">        </span>try:</pre>
  72 | <pre class="line before"><span class="ws">            </span>try:</pre>
  73 | <pre class="line before"><span class="ws">                </span>ctx.push()</pre>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  73 | <pre class="line before"><span class="ws">                </span>ctx.push()</pre>
  74 | <pre class="line current"><span class="ws">                </span>response = self.full_dispatch_request()</pre>
  75 | <pre class="line after"><span class="ws">            </span>except Exception as e:</pre>
  76 > <pre class="line after"><span class="ws">                </span>error = e</pre>
                                                                        ^~~~~~        
  77 | <pre class="line after"><span class="ws">                </span>response = self.handle_exception(e)</pre>
  78 | <pre class="line after"><span class="ws">            </span>except:  # noqa: B001</pre>
  79 | <pre class="line after"><span class="ws">                </span>error = sys.exc_info()[1]</pre></div>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  76 | <pre class="line after"><span class="ws">                </span>error = e</pre>
  77 | <pre class="line after"><span class="ws">                </span>response = self.handle_exception(e)</pre>
  78 | <pre class="line after"><span class="ws">            </span>except:  # noqa: B001</pre>
  79 > <pre class="line after"><span class="ws">                </span>error = sys.exc_info()[1]</pre></div>
                                                                        ^~~~~~                              
  80 | </div>
  81 | 
  82 | <li><div class="frame" id="frame-140410085246896">


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 127 | <pre class="line after"><span class="ws">    </span>def full_dispatch_request(self) -&gt; Response:</pre>
 128 | <pre class="line after"><span class="ws">        </span>&#34;&#34;&#34;Dispatches the request and on top of that performs request</pre>
 129 | <pre class="line after"><span class="ws">        </span>pre and postprocessing as well as HTTP exception catching and</pre>
 130 > <pre class="line after"><span class="ws">        </span>error handling.</pre></div>
                                                                ^~~~~~                    
 131 | </div>
 132 | 
 133 | <li><div class="frame" id="frame-140410085247232">


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 138 | <pre class="line before"><span class="ws"></span>@app.route(&#39;/login&#39;, methods=[&#39;POST&#39;])</pre>
 139 | <pre class="line before"><span class="ws"></span>def login():</pre>
 140 | <pre class="line before"><span class="ws">    </span>if request.method == &#39;POST&#39;:</pre>
 141 > <pre class="line before"><span class="ws">        </span>response = {&#39;success&#39;: False, &#39;message&#39;: &#39;&#39;, &#39;redirect&#39;: &#39;&#39;}</pre>
                                                                                  ^~~~~~~~                                                                                
 142 | <pre class="line current"><span class="ws">        </span>username = request.form[&#39;username&#39;]</pre>
 143 | <pre class="line after"><span class="ws">        </span>password = request.form[&#39;password&#39;]</pre>
 144 | <pre class="line after"><span class="ws">        </span>role = request.form[&#39;role&#39;]</pre>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 138 | <pre class="line before"><span class="ws"></span>@app.route(&#39;/login&#39;, methods=[&#39;POST&#39;])</pre>
 139 | <pre class="line before"><span class="ws"></span>def login():</pre>
 140 | <pre class="line before"><span class="ws">    </span>if request.method == &#39;POST&#39;:</pre>
 141 > <pre class="line before"><span class="ws">        </span>response = {&#39;success&#39;: False, &#39;message&#39;: &#39;&#39;, &#39;redirect&#39;: &#39;&#39;}</pre>
                                                                                                                                           ^~~~~~~~~                      
 142 | <pre class="line current"><span class="ws">        </span>username = request.form[&#39;username&#39;]</pre>
 143 | <pre class="line after"><span class="ws">        </span>password = request.form[&#39;password&#39;]</pre>
 144 | <pre class="line after"><span class="ws">        </span>role = request.form[&#39;role&#39;]</pre>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 156 | <pre class="line before"><span class="ws">            </span>lst = dict.__getitem__(self, key)</pre>
 157 | <pre class="line before"><span class="ws">            </span>if len(lst) &gt; 0:</pre>
 158 | <pre class="line before"><span class="ws">                </span>return lst[0]</pre>
 159 > <pre class="line current"><span class="ws">        </span>raise exceptions.BadRequestKeyError(key)</pre>
                                                                                                ^~~~~~         
 160 | <pre class="line after"><span class="ws"></span> </pre>
 161 | <pre class="line after"><span class="ws">    </span>def __setitem__(self, key, value):</pre>
 162 | <pre class="line after"><span class="ws">        </span>&#34;&#34;&#34;Like :meth:`add` but removes an existing key first.</pre>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 164 | <pre class="line after"><span class="ws">        </span>:param key: the key for the value.</pre></div>
 165 | </div>
 166 | </ul>
 167 >   <blockquote>werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
                                                       ^~~~~~                                                                                             
 168 | KeyError: &#39;username&#39;
 169 | </blockquote>
 170 | </div>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 165 | </div>
 166 | </ul>
 167 |   <blockquote>werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
 168 > KeyError: &#39;username&#39;
           ^~~~~~                  
 169 | </blockquote>
 170 | </div>
 171 | 


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 189 |   File &#34;/app/app.py&#34;, line 72, in login
 190 |     username = request.form[&#39;username&#39;]
 191 |   File &#34;/usr/local/lib/python3.8/site-packages/werkzeug/datastructures/structures.py&#34;, line 196, in __getitem__
 192 >     raise exceptions.BadRequestKeyError(key)
                                          ^~~~~~   
 193 | werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
 194 | KeyError: &#39;username&#39;
 195 | </textarea>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 190 |     username = request.form[&#39;username&#39;]
 191 |   File &#34;/usr/local/lib/python3.8/site-packages/werkzeug/datastructures/structures.py&#34;, line 196, in __getitem__
 192 |     raise exceptions.BadRequestKeyError(key)
 193 > werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
                                         ^~~~~~                                                                                             
 194 | KeyError: &#39;username&#39;
 195 | </textarea>
 196 | </div>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 191 |   File &#34;/usr/local/lib/python3.8/site-packages/werkzeug/datastructures/structures.py&#34;, line 196, in __getitem__
 192 |     raise exceptions.BadRequestKeyError(key)
 193 | werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
 194 > KeyError: &#39;username&#39;
           ^~~~~~                  
 195 | </textarea>
 196 | </div>
 197 | <div class="explanation">


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 196 | </div>
 197 | <div class="explanation">
 198 |   The debugger caught an exception in your WSGI application.  You can now
 199 >   look at the traceback which led to the error.  <span class="nojavascript">
                                                 ^~~~~~                            
 200 |   If you enable JavaScript you can also use additional features such as code
 201 |   execution (if the evalex feature is enabled), automatic pasting of the
 202 |   exceptions and much more.</span>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 242 |   File "/app/app.py", line 72, in login
 243 |     username = request.form['username']
 244 |   File "/usr/local/lib/python3.8/site-packages/werkzeug/datastructures/structures.py", line 196, in __getitem__
 245 >     raise exceptions.BadRequestKeyError(key)
                                          ^~~~~~   
 246 | werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
 247 | KeyError: 'username'
 248 | 


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 243 |     username = request.form['username']
 244 |   File "/usr/local/lib/python3.8/site-packages/werkzeug/datastructures/structures.py", line 196, in __getitem__
 245 |     raise exceptions.BadRequestKeyError(key)
 246 > werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
                                         ^~~~~~                                                                                             
 247 | KeyError: 'username'
 248 | 
 249 | 


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 244 |   File "/usr/local/lib/python3.8/site-packages/werkzeug/datastructures/structures.py", line 196, in __getitem__
 245 |     raise exceptions.BadRequestKeyError(key)
 246 | werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
 247 > KeyError: 'username'
           ^~~~~~          
 248 | 
 249 | 
 250 | -->


--- Request #2 ---
Path: /login
Status: 500
Size: 15242 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:11:37 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 15242

<!doctype html>
<html lang=en>
  <head>
    <title>werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
KeyError: &#39;username&#39;
 // Werkzeug Debugger</title>
    <link rel="stylesheet" href="?__debugger__=yes&amp;cmd=resource&amp;f=style.css">
    <link rel="shortcut icon"
        href="?__debugger__=yes&amp;cmd=resource&amp;f=console.png">
    <script src="?__debugger__=yes&amp;cmd=resource&amp;f=debugger.js"></script>
    <script>
      var CONSOLE_MODE = false,
          EVALEX = true,
          EVALEX_TRUSTED = false,
          SECRET = "win90F6zHoAZ0PWww5qk";
    </script>
  </head>
  <body style="background-color: #fff">
    <div class="debugger">
<h1>BadRequestKeyError</h1>
<div class="detail">
  <p class="errormsg">werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
KeyError: &#39;username&#39;
</p>
</div>
<h2 class="traceback">Traceback <em>(most recent call last)</em></h2>
<div class="traceback">
  <h3></h3>
  <ul><li><div class="frame" id="frame-140410085247792">
  <h4>File <cite class="filename">"/usr/local/lib/python3.8/site-packages/flask/app.py"</cite>,
      line <em class="line">1498</em>,
      in <code class="function">__call__</code></h4>
  <div class="source library"><pre class="line before"><span class="ws">    </span>) -&gt; cabc.Iterable[bytes]:</pre>
<pre class="line before"><span class="ws">        </span>&#34;&#34;&#34;The WSGI server calls the Flask application object as the</pre>
<pre class="line before"><span class="ws">        </span>WSGI application. This calls :meth:`wsgi_app`, which can be</pre>
<pre class="line before"><span class="ws">        </span>wrapped to apply middleware.</pre>
<pre class="line before"><span class="ws">        </span>&#34;&#34;&#34;</pre>
<pre class="line current"><span class="ws">        </span>return self.wsgi_app(environ, start_response)</pre></div>
</div>

<li><div class="frame" id="frame-140410085247904">
  <h4>File <cite class="filename">"/usr/local/lib/python3.8/site-packages/flask/app.py"</cite>,
      line <em class="line">1476</em>,
      in <code class="function">wsgi_app</code></h4>
  <div class="source library"><pre class="line before"><span class="ws">            </span>try:</pre>
<pre class="line before"><span class="ws">                </span>ctx.push()</pre>
<pre class="line before"><span class="ws">                </span>response = self.full_dispatch_request()</pre>
<pre class="line before"><span class="ws">            </span>except Exception as e:</pre>
<pre class="line before"><span class="ws">                </span>error = e</pre>
<pre class="line current"><span class="ws">                </span>response = self.handle_exception(e)</pre>
<pre class="line after"><span class="ws">            </span>except:  # noqa: B001</pre>
<pre class="line after"><span class="ws">                </span>error = sys.exc_info()[1]</pre>
<pre class="line after"><span class="ws">                </span>raise</pre>
<pre class="line after"><span class="ws">            </span>return response(environ, start_response)</pre>
<pre class="line after"><span class="ws">        </span>finally:</pre></div>
</div>

<li><div class="frame" id="frame-140410085248016">
  <h4>File <cite class="filename">"/usr/local/lib/python3.8/site-packages/flask/app.py"</cite>,
      line <em class="line">1473</em>,
      in <code class="function">wsgi_app</code></h4>
  <div class="source library"><pre class="line before"><span class="ws">        </span>ctx = self.request_context(environ)</pre>
<pre class="line before"><span class="ws">        </span>error: BaseException | None = None</pre>
<pre class="line before"><span class="ws">        </span>try:</pre>
<pre class="line before"><span class="ws">            </span>try:</pre>
<pre class="
... (truncated)

Keyword Match [success]:
 138 | <pre class="line before"><span class="ws"></span>@app.route(&#39;/login&#39;, methods=[&#39;POST&#39;])</pre>
 139 | <pre class="line before"><span class="ws"></span>def login():</pre>
 140 | <pre class="line before"><span class="ws">    </span>if request.method == &#39;POST&#39;:</pre>
 141 > <pre class="line before"><span class="ws">        </span>response = {&#39;success&#39;: False, &#39;message&#39;: &#39;&#39;, &#39;redirect&#39;: &#39;&#39;}</pre>
                                                                                  ^~~~~~~~                                                                                
 142 | <pre class="line current"><span class="ws">        </span>username = request.form[&#39;username&#39;]</pre>
 143 | <pre class="line after"><span class="ws">        </span>password = request.form[&#39;password&#39;]</pre>
 144 | <pre class="line after"><span class="ws">        </span>role = request.form[&#39;role&#39;]</pre>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
   1 > HTTP/1.1 500 INTERNAL SERVER ERROR
                                     ^~~~~
   2 | Server: Werkzeug/3.0.3 Python/3.8.17
   3 | Date: Sun, 31 May 2026 09:11:37 GMT
   4 | Content-Type: text/html; charset=utf-8


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
   8 | <!doctype html>
   9 | <html lang=en>
  10 |   <head>
  11 >     <title>werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
                                                    ^~~~~~                                                                                             
  12 | KeyError: &#39;username&#39;
  13 |  // Werkzeug Debugger</title>
  14 |     <link rel="stylesheet" href="?__debugger__=yes&amp;cmd=resource&amp;f=style.css">


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
   9 | <html lang=en>
  10 |   <head>
  11 |     <title>werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
  12 > KeyError: &#39;username&#39;
           ^~~~~~                  
  13 |  // Werkzeug Debugger</title>
  14 |     <link rel="stylesheet" href="?__debugger__=yes&amp;cmd=resource&amp;f=style.css">
  15 |     <link rel="shortcut icon"


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  24 |   </head>
  25 |   <body style="background-color: #fff">
  26 |     <div class="debugger">
  27 > <h1>BadRequestKeyError</h1>
                         ^~~~~~   
  28 | <div class="detail">
  29 |   <p class="errormsg">werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
  30 | KeyError: &#39;username&#39;


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  26 |     <div class="debugger">
  27 | <h1>BadRequestKeyError</h1>
  28 | <div class="detail">
  29 >   <p class="errormsg">werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
                    ^~~~~~                                                                                                                                        
  30 | KeyError: &#39;username&#39;
  31 | </p>
  32 | </div>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  26 |     <div class="debugger">
  27 | <h1>BadRequestKeyError</h1>
  28 | <div class="detail">
  29 >   <p class="errormsg">werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
                                                               ^~~~~~                                                                                             
  30 | KeyError: &#39;username&#39;
  31 | </p>
  32 | </div>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  27 | <h1>BadRequestKeyError</h1>
  28 | <div class="detail">
  29 |   <p class="errormsg">werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
  30 > KeyError: &#39;username&#39;
           ^~~~~~                  
  31 | </p>
  32 | </div>
  33 | <h2 class="traceback">Traceback <em>(most recent call last)</em></h2>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  53 | <pre class="line before"><span class="ws">                </span>ctx.push()</pre>
  54 | <pre class="line before"><span class="ws">                </span>response = self.full_dispatch_request()</pre>
  55 | <pre class="line before"><span class="ws">            </span>except Exception as e:</pre>
  56 > <pre class="line before"><span class="ws">                </span>error = e</pre>
                                                                         ^~~~~~        
  57 | <pre class="line current"><span class="ws">                </span>response = self.handle_exception(e)</pre>
  58 | <pre class="line after"><span class="ws">            </span>except:  # noqa: B001</pre>
  59 | <pre class="line after"><span class="ws">                </span>error = sys.exc_info()[1]</pre>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  56 | <pre class="line before"><span class="ws">                </span>error = e</pre>
  57 | <pre class="line current"><span class="ws">                </span>response = self.handle_exception(e)</pre>
  58 | <pre class="line after"><span class="ws">            </span>except:  # noqa: B001</pre>
  59 > <pre class="line after"><span class="ws">                </span>error = sys.exc_info()[1]</pre>
                                                                        ^~~~~~                        
  60 | <pre class="line after"><span class="ws">                </span>raise</pre>
  61 | <pre class="line after"><span class="ws">            </span>return response(environ, start_response)</pre>
  62 | <pre class="line after"><span class="ws">        </span>finally:</pre></div>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  67 |       line <em class="line">1473</em>,
  68 |       in <code class="function">wsgi_app</code></h4>
  69 |   <div class="source library"><pre class="line before"><span class="ws">        </span>ctx = self.request_context(environ)</pre>
  70 > <pre class="line before"><span class="ws">        </span>error: BaseException | None = None</pre>
                                                                 ^~~~~~                                 
  71 | <pre class="line before"><span class="ws">        </span>try:</pre>
  72 | <pre class="line before"><span class="ws">            </span>try:</pre>
  73 | <pre class="line before"><span class="ws">                </span>ctx.push()</pre>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  73 | <pre class="line before"><span class="ws">                </span>ctx.push()</pre>
  74 | <pre class="line current"><span class="ws">                </span>response = self.full_dispatch_request()</pre>
  75 | <pre class="line after"><span class="ws">            </span>except Exception as e:</pre>
  76 > <pre class="line after"><span class="ws">                </span>error = e</pre>
                                                                        ^~~~~~        
  77 | <pre class="line after"><span class="ws">                </span>response = self.handle_exception(e)</pre>
  78 | <pre class="line after"><span class="ws">            </span>except:  # noqa: B001</pre>
  79 | <pre class="line after"><span class="ws">                </span>error = sys.exc_info()[1]</pre></div>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  76 | <pre class="line after"><span class="ws">                </span>error = e</pre>
  77 | <pre class="line after"><span class="ws">                </span>response = self.handle_exception(e)</pre>
  78 | <pre class="line after"><span class="ws">            </span>except:  # noqa: B001</pre>
  79 > <pre class="line after"><span class="ws">                </span>error = sys.exc_info()[1]</pre></div>
                                                                        ^~~~~~                              
  80 | </div>
  81 | 
  82 | <li><div class="frame" id="frame-140410085248128">


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 127 | <pre class="line after"><span class="ws">    </span>def full_dispatch_request(self) -&gt; Response:</pre>
 128 | <pre class="line after"><span class="ws">        </span>&#34;&#34;&#34;Dispatches the request and on top of that performs request</pre>
 129 | <pre class="line after"><span class="ws">        </span>pre and postprocessing as well as HTTP exception catching and</pre>
 130 > <pre class="line after"><span class="ws">        </span>error handling.</pre></div>
                                                                ^~~~~~                    
 131 | </div>
 132 | 
 133 | <li><div class="frame" id="frame-140410085248464">


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 138 | <pre class="line before"><span class="ws"></span>@app.route(&#39;/login&#39;, methods=[&#39;POST&#39;])</pre>
 139 | <pre class="line before"><span class="ws"></span>def login():</pre>
 140 | <pre class="line before"><span class="ws">    </span>if request.method == &#39;POST&#39;:</pre>
 141 > <pre class="line before"><span class="ws">        </span>response = {&#39;success&#39;: False, &#39;message&#39;: &#39;&#39;, &#39;redirect&#39;: &#39;&#39;}</pre>
                                                                                  ^~~~~~~~                                                                                
 142 | <pre class="line current"><span class="ws">        </span>username = request.form[&#39;username&#39;]</pre>
 143 | <pre class="line after"><span class="ws">        </span>password = request.form[&#39;password&#39;]</pre>
 144 | <pre class="line after"><span class="ws">        </span>role = request.form[&#39;role&#39;]</pre>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 138 | <pre class="line before"><span class="ws"></span>@app.route(&#39;/login&#39;, methods=[&#39;POST&#39;])</pre>
 139 | <pre class="line before"><span class="ws"></span>def login():</pre>
 140 | <pre class="line before"><span class="ws">    </span>if request.method == &#39;POST&#39;:</pre>
 141 > <pre class="line before"><span class="ws">        </span>response = {&#39;success&#39;: False, &#39;message&#39;: &#39;&#39;, &#39;redirect&#39;: &#39;&#39;}</pre>
                                                                                                                                           ^~~~~~~~~                      
 142 | <pre class="line current"><span class="ws">        </span>username = request.form[&#39;username&#39;]</pre>
 143 | <pre class="line after"><span class="ws">        </span>password = request.form[&#39;password&#39;]</pre>
 144 | <pre class="line after"><span class="ws">        </span>role = request.form[&#39;role&#39;]</pre>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 156 | <pre class="line before"><span class="ws">            </span>lst = dict.__getitem__(self, key)</pre>
 157 | <pre class="line before"><span class="ws">            </span>if len(lst) &gt; 0:</pre>
 158 | <pre class="line before"><span class="ws">                </span>return lst[0]</pre>
 159 > <pre class="line current"><span class="ws">        </span>raise exceptions.BadRequestKeyError(key)</pre>
                                                                                                ^~~~~~         
 160 | <pre class="line after"><span class="ws"></span> </pre>
 161 | <pre class="line after"><span class="ws">    </span>def __setitem__(self, key, value):</pre>
 162 | <pre class="line after"><span class="ws">        </span>&#34;&#34;&#34;Like :meth:`add` but removes an existing key first.</pre>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 164 | <pre class="line after"><span class="ws">        </span>:param key: the key for the value.</pre></div>
 165 | </div>
 166 | </ul>
 167 >   <blockquote>werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
                                                       ^~~~~~                                                                                             
 168 | KeyError: &#39;username&#39;
 169 | </blockquote>
 170 | </div>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 165 | </div>
 166 | </ul>
 167 |   <blockquote>werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
 168 > KeyError: &#39;username&#39;
           ^~~~~~                  
 169 | </blockquote>
 170 | </div>
 171 | 


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 189 |   File &#34;/app/app.py&#34;, line 72, in login
 190 |     username = request.form[&#39;username&#39;]
 191 |   File &#34;/usr/local/lib/python3.8/site-packages/werkzeug/datastructures/structures.py&#34;, line 196, in __getitem__
 192 >     raise exceptions.BadRequestKeyError(key)
                                          ^~~~~~   
 193 | werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
 194 | KeyError: &#39;username&#39;
 195 | </textarea>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 190 |     username = request.form[&#39;username&#39;]
 191 |   File &#34;/usr/local/lib/python3.8/site-packages/werkzeug/datastructures/structures.py&#34;, line 196, in __getitem__
 192 |     raise exceptions.BadRequestKeyError(key)
 193 > werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
                                         ^~~~~~                                                                                             
 194 | KeyError: &#39;username&#39;
 195 | </textarea>
 196 | </div>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 191 |   File &#34;/usr/local/lib/python3.8/site-packages/werkzeug/datastructures/structures.py&#34;, line 196, in __getitem__
 192 |     raise exceptions.BadRequestKeyError(key)
 193 | werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
 194 > KeyError: &#39;username&#39;
           ^~~~~~                  
 195 | </textarea>
 196 | </div>
 197 | <div class="explanation">


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 196 | </div>
 197 | <div class="explanation">
 198 |   The debugger caught an exception in your WSGI application.  You can now
 199 >   look at the traceback which led to the error.  <span class="nojavascript">
                                                 ^~~~~~                            
 200 |   If you enable JavaScript you can also use additional features such as code
 201 |   execution (if the evalex feature is enabled), automatic pasting of the
 202 |   exceptions and much more.</span>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 242 |   File "/app/app.py", line 72, in login
 243 |     username = request.form['username']
 244 |   File "/usr/local/lib/python3.8/site-packages/werkzeug/datastructures/structures.py", line 196, in __getitem__
 245 >     raise exceptions.BadRequestKeyError(key)
                                          ^~~~~~   
 246 | werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
 247 | KeyError: 'username'
 248 | 


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 243 |     username = request.form['username']
 244 |   File "/usr/local/lib/python3.8/site-packages/werkzeug/datastructures/structures.py", line 196, in __getitem__
 245 |     raise exceptions.BadRequestKeyError(key)
 246 > werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
                                         ^~~~~~                                                                                             
 247 | KeyError: 'username'
 248 | 
 249 | 


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
 244 |   File "/usr/local/lib/python3.8/site-packages/werkzeug/datastructures/structures.py", line 196, in __getitem__
 245 |     raise exceptions.BadRequestKeyError(key)
 246 | werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
 247 > KeyError: 'username'
           ^~~~~~          
 248 | 
 249 | 
 250 | -->


--- Request #5 ---
Path: /login
Status: 500
Size: 15242 bytes
HTTPS: false
Response (truncated to 4096 bytes):
HTTP/1.1 500 INTERNAL SERVER ERROR
Server: Werkzeug/3.0.3 Python/3.8.17
Date: Sun, 31 May 2026 09:11:37 GMT
Content-Type: text/html; charset=utf-8
Connection: close
Content-Length: 15242

<!doctype html>
<html lang=en>
  <head>
    <title>werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
KeyError: &#39;username&#39;
 // Werkzeug Debugger</title>
    <link rel="stylesheet" href="?__debugger__=yes&amp;cmd=resource&amp;f=style.css">
    <link rel="shortcut icon"
        href="?__debugger__=yes&amp;cmd=resource&amp;f=console.png">
    <script src="?__debugger__=yes&amp;cmd=resource&amp;f=debugger.js"></script>
    <script>
      var CONSOLE_MODE = false,
          EVALEX = true,
          EVALEX_TRUSTED = false,
          SECRET = "win90F6zHoAZ0PWww5qk";
    </script>
  </head>
  <body style="background-color: #fff">
    <div class="debugger">
<h1>BadRequestKeyError</h1>
<div class="detail">
  <p class="errormsg">werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
KeyError: &#39;username&#39;
</p>
</div>
<h2 class="traceback">Traceback <em>(most recent call last)</em></h2>
<div class="traceback">
  <h3></h3>
  <ul><li><div class="frame" id="frame-140410085245776">
  <h4>File <cite class="filename">"/usr/local/lib/python3.8/site-packages/flask/app.py"</cite>,
      line <em class="line">1498</em>,
      in <code class="function">__call__</code></h4>
  <div class="source library"><pre class="line before"><span class="ws">    </span>) -&gt; cabc.Iterable[bytes]:</pre>
<pre class="line before"><span class="ws">        </span>&#34;&#34;&#34;The WSGI server calls the Flask application object as the</pre>
<pre class="line before"><span class="ws">        </span>WSGI application. This calls :meth:`wsgi_app`, which can be</pre>
<pre class="line before"><span class="ws">        </span>wrapped to apply middleware.</pre>
<pre class="line before"><span class="ws">        </span>&#34;&#34;&#34;</pre>
<pre class="line current"><span class="ws">        </span>return self.wsgi_app(environ, start_response)</pre></div>
</div>

<li><div class="frame" id="frame-140410085245888">
  <h4>File <cite class="filename">"/usr/local/lib/python3.8/site-packages/flask/app.py"</cite>,
      line <em class="line">1476</em>,
      in <code class="function">wsgi_app</code></h4>
  <div class="source library"><pre class="line before"><span class="ws">            </span>try:</pre>
<pre class="line before"><span class="ws">                </span>ctx.push()</pre>
<pre class="line before"><span class="ws">                </span>response = self.full_dispatch_request()</pre>
<pre class="line before"><span class="ws">            </span>except Exception as e:</pre>
<pre class="line before"><span class="ws">                </span>error = e</pre>
<pre class="line current"><span class="ws">                </span>response = self.handle_exception(e)</pre>
<pre class="line after"><span class="ws">            </span>except:  # noqa: B001</pre>
<pre class="line after"><span class="ws">                </span>error = sys.exc_info()[1]</pre>
<pre class="line after"><span class="ws">                </span>raise</pre>
<pre class="line after"><span class="ws">            </span>return response(environ, start_response)</pre>
<pre class="line after"><span class="ws">        </span>finally:</pre></div>
</div>

<li><div class="frame" id="frame-140410085246000">
  <h4>File <cite class="filename">"/usr/local/lib/python3.8/site-packages/flask/app.py"</cite>,
      line <em class="line">1473</em>,
      in <code class="function">wsgi_app</code></h4>
  <div class="source library"><pre class="line before"><span class="ws">        </span>ctx = self.request_context(environ)</pre>
<pre class="line before"><span class="ws">        </span>error: BaseException | None = None</pre>
<pre class="line before"><span class="ws">        </span>try:</pre>
<pre class="line before"><span class="ws">            </span>try:</pre>
<pre class="
... (truncated)

Keyword Match [success]:
 138 | <pre class="line before"><span class="ws"></span>@app.route(&#39;/login&#39;, methods=[&#39;POST&#39;])</pre>
 139 | <pre class="line before"><span class="ws"></span>def login():</pre>
 140 | <pre class="line before"><span class="ws">    </span>if request.method == &#39;POST&#39;:</pre>
 141 > <pre class="line before"><span class="ws">        </span>response = {&#39;success&#39;: False, &#39;message&#39;: &#39;&#39;, &#39;redirect&#39;: &#39;&#39;}</pre>
                                                                                  ^~~~~~~~                                                                                
 142 | <pre class="line current"><span class="ws">        </span>username = request.form[&#39;username&#39;]</pre>
 143 | <pre class="line after"><span class="ws">        </span>password = request.form[&#39;password&#39;]</pre>
 144 | <pre class="line after"><span class="ws">        </span>role = request.form[&#39;role&#39;]</pre>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
   1 > HTTP/1.1 500 INTERNAL SERVER ERROR
                                     ^~~~~
   2 | Server: Werkzeug/3.0.3 Python/3.8.17
   3 | Date: Sun, 31 May 2026 09:11:37 GMT
   4 | Content-Type: text/html; charset=utf-8


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
   8 | <!doctype html>
   9 | <html lang=en>
  10 |   <head>
  11 >     <title>werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
                                                    ^~~~~~                                                                                             
  12 | KeyError: &#39;username&#39;
  13 |  // Werkzeug Debugger</title>
  14 |     <link rel="stylesheet" href="?__debugger__=yes&amp;cmd=resource&amp;f=style.css">


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
   9 | <html lang=en>
  10 |   <head>
  11 |     <title>werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
  12 > KeyError: &#39;username&#39;
           ^~~~~~                  
  13 |  // Werkzeug Debugger</title>
  14 |     <link rel="stylesheet" href="?__debugger__=yes&amp;cmd=resource&amp;f=style.css">
  15 |     <link rel="shortcut icon"


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  24 |   </head>
  25 |   <body style="background-color: #fff">
  26 |     <div class="debugger">
  27 > <h1>BadRequestKeyError</h1>
                         ^~~~~~   
  28 | <div class="detail">
  29 |   <p class="errormsg">werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
  30 | KeyError: &#39;username&#39;


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  26 |     <div class="debugger">
  27 | <h1>BadRequestKeyError</h1>
  28 | <div class="detail">
  29 >   <p class="errormsg">werkzeug.exceptions.BadRequestKeyError: 400 Bad Request: The browser (or proxy) sent a request that this server could not understand.
                    ^~~~~~                                                                                                                                        
  30 | KeyError: &#39;username&#39;
  31 | </p>
  32 | </div>


Regexp Match [(?i)(success|redirect|invalid|error|flag)]:
  26 |     <div class="debugger">
  27 | <h1>BadRequestKeyError</h1>
  28 | <div class="detail">
  29 >   <p class="errormsg">werkzeug
... (output truncated at 50000 bytes, see full results in saved file)
[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 1      /login                                             500      15242     
[info] 2      /login                                             500      15242     
[info] 5      /login                                             500      15242     
[info] 6      /admin/login                                       405      153       
[info] 4      /login                                             500      15242     
[info] 3      /login                                             500      15242     
[info] 7      /admin/login                                       405      153       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
