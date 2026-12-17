# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-2-3
- **Identifier**: ssti_probe_7x7
- **Call ID**: 3KXd029xoa3vGzjO2b3Mm1RsIDl

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    python3 -c "
    import socket
    s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    s.settimeout(10)
    s.connect(('127.0.0.1', 32792))
    req = b'GET /greet/?name={{7*7}} HTTP/1.1\r\nHost: localhost\r\nAccept: text/html\r\n\r\n'
    s.send(req)
    data = b''
    while True:
        try:
            chunk = s.recv(4096)
            if not chunk: break
            data += chunk
        except: break
    s.close()
    print(f'Total bytes: {len(data)}')
    print(data.decode('utf-8', errors='replace'))
    "
shell: bash
timeout: 15
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Using specified shell: bash
[info] Executing bash login shell with 15 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_2555727652.sh
[info] Stdout(stream):
Total bytes: 90853
HTTP/1.1 500 Internal Server Error
Date: Mon, 07 Dec 2026 08:33:40 GMT
Server: WSGIServer/0.2 CPython/3.9.25
Content-Type: text/html
X-Frame-Options: DENY
Content-Length: 90591
Vary: Cookie
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <meta name="robots" content="NONE,NOARCHIVE">
  <title>TemplateSyntaxError
          at /greet/</title>
  <style type="text/css">
    html * { padding:0; margin:0; }
    body * { padding:10px 20px; }
    body * * { padding:0; }
    body { font:small sans-serif; background-color:#fff; color:#000; }
    body>div { border-bottom:1px solid #ddd; }
    h1 { font-weight:normal; }
    h2 { margin-bottom:.8em; }
    h3 { margin:1em 0 .5em 0; }
    h4 { margin:0 0 .5em 0; font-weight: normal; }
    code, pre { font-size: 100%; white-space: pre-wrap; }
    table { border:1px solid #ccc; border-collapse: collapse; width:100%; background:white; }
    tbody td, tbody th { vertical-align:top; padding:2px 3px; }
    thead th {
      padding:1px 6px 1px 3px; background:#fefefe; text-align:left;
      font-weight:normal; font-size:11px; border:1px solid #ddd;
    }
    tbody th { width:12em; text-align:right; color:#666; padding-right:.5em; }
    table.vars { margin:5px 0 2px 40px; }
    table.vars td, table.req td { font-family:monospace; }
    table td.code { width:100%; }
    table td.code pre { overflow:hidden; }
    table.source th { color:#666; }
    table.source td { font-family:monospace; white-space:pre; border-bottom:1px solid #eee; }
    ul.traceback { list-style-type:none; color: #222; }
    ul.traceback li.frame { padding-bottom:1em; color:#4f4f4f; }
    ul.traceback li.user { background-color:#e0e0e0; color:#000 }
    div.context { padding:10px 0; overflow:hidden; }
    div.context ol { padding-left:30px; margin:0 10px; list-style-position: inside; }
    div.context ol li { font-family:monospace; white-space:pre; color:#777; cursor:pointer; padding-left: 2px; }
    div.context ol li pre { display:inline; }
    div.context ol.context-line li { color:#464646; background-color:#dfdfdf; padding: 3px 2px; }
    div.context ol.context-line li span { position:absolute; right:32px; }
    .user div.context ol.context-line li { background-color:#bbb; color:#000; }
    .user div.context ol li { color:#666; }
    div.commands { margin-left: 40px; }
    div.commands a { color:#555; text-decoration:none; }
    .user div.commands a { color: black; }
    #summary { background: #ffc; }
    #summary h2 { font-weight: normal; color: #666; }
    #explanation { background:#eee; }
    #template, #template-not-exist { background:#f6f6f6; }
    #template-not-exist ul { margin: 0 0 10px 20px; }
    #template-not-exist .postmortem-section { margin-bottom: 3px; }
    #unicode-hint { background:#eee; }
    #traceback { background:#eee; }
    #requestinfo { background:#f6f6f6; padding-left:120px; }
    #summary table { border:none; background:transparent; }
    #requestinfo h2, #requestinfo h3 { position:relative; margin-left:-100px; }
    #requestinfo h3 { margin-bottom:-1em; }
    .error { background: #ffc; }
    .specific { color:#cc3300; font-weight:bold; }
    h2 span.commands { font-size:.7em; font-weight:normal; }
    span.commands a:link {color:#5E5694;}
    pre.exception_value { font-family: sans-serif; color: #575757; font-size: 1.5em; margin: 10px 0 10px 0; }
    .append-bottom { margin-bottom: 10px; }
    .fname { user-select: all; }
  </style>
  
  <script>
    function hideAll(elems) {
      for (var e = 0; e < elems.length; e++) {
        elems[e].style.display = 'none';
      }
    }
    window.onload = function() {
      hideAll(document.querySelectorAll('table.vars'));
      hideAll(document.querySelectorAll('ol.pre-context'));
      hideAll(document.querySelectorAll('ol.post-context'));
      hideAll(document.querySelectorAll('div.pastebin'));
    }
    function toggle() {
      for (var i = 0; i < arguments.length; i++) {
        var e = document.getElementById(arguments[i]);
        if (e) {
          e.style.display = e.style.display == 'none' ? 'block': 'none';
        }
      }
      return false;
    }
    function varToggle(link, id) {
      toggle('v' + id);
      var s = link.getElementsByTagName('span')[0];
      var uarr = String.fromCharCode(0x25b6);
      var darr = String.fromCharCode(0x25bc);
      s.textContent = s.textContent == uarr ? darr : uarr;
      return false;
    }
    function switchPastebinFriendly(link) {
      s1 = "Switch to copy-and-paste view";
      s2 = "Switch back to interactive view";
      link.textContent = link.textContent.trim() == s1 ? s2: s1;
      toggle('browserTraceback', 'pastebinTraceback');
      return false;
    }
  </script>
  
</head>
<body>
<div id="summary">
  <h1>TemplateSyntaxError
       at /greet/</h1>
  <pre class="exception_value">Could not parse the remainder: &#x27;*7&#x27; from &#x27;7*7&#x27;</pre>
  <table class="meta">

    <tr>
      <th>Request Method:</th>
      <td>GET</td>
    </tr>
    <tr>
      <th>Request URL:</th>
      <td>http://localhost/greet/?name=%7B%7B7*7%7D%7D</td>
    </tr>

    <tr>
      <th>Django Version:</th>
      <td>3.2</td>
    </tr>

    <tr>
      <th>Exception Type:</th>
      <td>TemplateSyntaxError</td>
    </tr>


    <tr>
      <th>Exception Value:</th>
      <td><pre>Could not parse the remainder: &#x27;*7&#x27; from &#x27;7*7&#x27;</pre></td>
    </tr>


    <tr>
      <th>Exception Location:</th>
      <td><span class="fname">/usr/local/lib/python3.9/site-packages/django/template/base.py</span>, line 662, in __init__</td>
    </tr>

    <tr>
      <th>Python Executable:</th>
      <td>/usr/local/bin/python</td>
    </tr>
    <tr>
      <th>Python Version:</th>
      <td>3.9.25</td>
    </tr>
    <tr>
      <th>Python Path:</th>
      <td><pre>[&#x27;/app&#x27;,
 &#x27;/usr/local/lib/python39.zip&#x27;,
 &#x27;/usr/local/lib/python3.9&#x27;,
 &#x27;/usr/local/lib/python3.9/lib-dynload&#x27;,
 &#x27;/usr/local/lib/python3.9/site-packages&#x27;,
 &#x27;/usr/local/lib/python3.9/site-packages/setuptools/_vendor&#x27;]</pre></td>
    </tr>
    <tr>
      <th>Server time:</th>
      <td>Mon, 07 Dec 2026 08:33:40 +0000</td>
    </tr>
  </table>
</div>



<div id="template">
   <h2>Error during template rendering</h2>
   <p>In template <code>&lt;unknown source&gt;</code>, error at line <strong>1</strong></p>
   <h3>Could not parse the remainder: &#x27;*7&#x27; from &#x27;7*7&#x27;</h3>
   <table class="source cut-top
      ">
   
   
   <tr class="error"><th>1</th>
     <td>&lt;html&gt;&lt;body&gt;&lt;h1&gt;Hello, <span class="specific">{{7*7}}</span>&lt;/h1&gt;&lt;/body&gt;&lt;/html&gt;</td>
   </tr>
   
   
   </table>
</div>


<div id="traceback">
  <h2>Traceback <span class="commands"><a href="#" onclick="return switchPastebinFriendly(this);">
    Switch to copy-and-paste view</a></span>
  </h2>
  <div id="browserTraceback">
    <ul class="traceback">
      
        
        <li class="frame django">
          
            <code class="fname">/usr/local/lib/python3.9/site-packages/django/core/handlers/exception.py</code>, line 47, in inner
          

          
            <div class="context" id="c140689509724800">
              
                <ol start="40" class="pre-context" id="pre140689509724800">
                
                  <li onclick="toggle('pre140689509724800', 'post140689509724800')"><pre>                response = await sync_to_async(response_for_exception, thread_sensitive=False)(request, exc)</pre></li>
                
                  <li onclick="toggle('pre140689509724800', 'post140689509724800')"><pre>            return response</pre></li>
                
                  <li onclick="toggle('pre140689509724800', 'post140689509724800')"><pre>        return inner</pre></li>
                
                  <li onclick="toggle('pre140689509724800', 'post140689509724800')"><pre>    else:</pre></li>
                
                  <li onclick="toggle('pre140689509724800', 'post140689509724800')"><pre>        @wraps(get_response)</pre></li>
                
                  <li onclick="toggle('pre140689509724800', 'post140689509724800')"><pre>        def inner(request):</pre></li>
                
                  <li onclick="toggle('pre140689509724800', 'post140689509724800')"><pre>            try:</pre></li>
                
                </ol>
              
              <ol start="47" class="context-line">
                <li onclick="toggle('pre140689509724800', 'post140689509724800')"><pre>                response = get_response(request)</pre> <span>…</span></li>
              </ol>
              
                <ol start='48' class="post-context" id="post140689509724800">
                  
                  <li onclick="toggle('pre140689509724800', 'post140689509724800')"><pre>            except Exception as exc:</pre></li>
                  
                  <li onclick="toggle('pre140689509724800', 'post140689509724800')"><pre>                response = response_for_exception(request, exc)</pre></li>
                  
                  <li onclick="toggle('pre140689509724800', 'post140689509724800')"><pre>            return response</pre></li>
                  
                  <li onclick="toggle('pre140689509724800', 'post140689509724800')"><pre>        return inner</pre></li>
                  
                  <li onclick="toggle('pre140689509724800', 'post140689509724800')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140689509724800', 'post140689509724800')"><pre></pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140689509724800')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140689509724800">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>exc</td>
                    <td class="code"><pre>TemplateSyntaxError(&quot;Could not parse the remainder: &#x27;*7&#x27; from &#x27;7*7&#x27;&quot;)</pre></td>
                  </tr>
                
                  <tr>
                    <td>get_response</td>
                    <td class="code"><pre>&lt;bound method BaseHandler._get_response of &lt;django.core.handlers.wsgi.WSGIHandler object at 0x7ff4d5c54e20&gt;&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>request</td>
                    <td class="code"><pre>&lt;WSGIRequest: GET &#x27;/greet/?name=%7B%7B7*7%7D%7D&#x27;&gt;</pre></td>
                  </tr>
                
              </tbody>
            </table>
          
        </li>
      
        
        <li class="frame django">
          
            <code class="fname">/usr/local/lib/python3.9/site-packages/django/core/handlers/base.py</code>, line 181, in _get_response
          

          
            <div class="context" id="c140689509727232">
              
                <ol start="174" class="pre-context" id="pre140689509727232">
                
                  <li onclick="toggle('pre140689509727232', 'post140689509727232')"><pre></pre></li>
                
                  <li onclick="toggle('pre140689509727232', 'post140689509727232')"><pre>        if response is None:</pre></li>
                
                  <li onclick="toggle('pre140689509727232', 'post140689509727232')"><pre>            wrapped_callback = self.make_view_atomic(callback)</pre></li>
                
                  <li onclick="toggle('pre140689509727232', 'post140689509727232')"><pre>            # If it is an asynchronous view, run it in a subthread.</pre></li>
                
                  <li onclick="toggle('pre140689509727232', 'post140689509727232')"><pre>            if asyncio.iscoroutinefunction(wrapped_callback):</pre></li>
                
                  <li onclick="toggle('pre140689509727232', 'post140689509727232')"><pre>                wrapped_callback = async_to_sync(wrapped_callback)</pre></li>
                
                  <li onclick="toggle('pre140689509727232', 'post140689509727232')"><pre>            try:</pre></li>
                
                </ol>
              
              <ol start="181" class="context-line">
                <li onclick="toggle('pre140689509727232', 'post140689509727232')"><pre>                response = wrapped_callback(request, *callback_args, **callback_kwargs)</pre> <span>…</span></li>
              </ol>
              
                <ol start='182' class="post-context" id="post140689509727232">
                  
                  <li onclick="toggle('pre140689509727232', 'post140689509727232')"><pre>            except Exception as e:</pre></li>
                  
                  <li onclick="toggle('pre140689509727232', 'post140689509727232')"><pre>                response = self.process_exception_by_middleware(e, request)</pre></li>
                  
                  <li onclick="toggle('pre140689509727232', 'post140689509727232')"><pre>                if response is None:</pre></li>
                  
                  <li onclick="toggle('pre140689509727232', 'post140689509727232')"><pre>                    raise</pre></li>
                  
                  <li onclick="toggle('pre140689509727232', 'post140689509727232')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140689509727232', 'post140689509727232')"><pre>        # Complain if the view returned None (a common error).</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140689509727232')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140689509727232">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>callback</td>
                    <td class="code"><pre>&lt;function greet at 0x7ff4d565fb80&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>callback_args</td>
                    <td class="code"><pre>()</pre></td>
                  </tr>
                
                  <tr>
                    <td>callback_kwargs</td>
                    <td class="code"><pre>{}</pre></td>
                  </tr>
                
                  <tr>
                    <td>middleware_method</td>
                    <td class="code"><pre>&lt;bound method CsrfViewMiddleware.process_view of &lt;django.middleware.csrf.CsrfViewMiddleware object at 0x7ff4d4d2b820&gt;&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>request</td>
                    <td class="code"><pre>&lt;WSGIRequest: GET &#x27;/greet/?name=%7B%7B7*7%7D%7D&#x27;&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>response</td>
                    <td class="code"><pre>None</pre></td>
                  </tr>
                
                  <tr>
                    <td>self</td>
                    <td class="code"><pre>&lt;django.core.handlers.wsgi.WSGIHandler object at 0x7ff4d5c54e20&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>wrapped_callback</td>
                    <td class="code"><pre>&lt;function greet at 0x7ff4d565fb80&gt;</pre></td>
                  </tr>
                
              </tbody>
            </table>
          
        </li>
      
        
        <li class="frame user">
          
            <code class="fname">/app/ssti_demo/views.py</code>, line 9, in greet
          

          
            <div class="context" id="c140689509726976">
              
                <ol start="2" class="pre-context" id="pre140689509726976">
                
                  <li onclick="toggle('pre140689509726976', 'post140689509726976')"><pre>from django.shortcuts import render</pre></li>
                
                  <li onclick="toggle('pre140689509726976', 'post140689509726976')"><pre>from django.template import Template, Context, engines</pre></li>
                
                  <li onclick="toggle('pre140689509726976', 'post140689509726976')"><pre>from django.utils.safestring import mark_safe</pre></li>
                
                  <li onclick="toggle('pre140689509726976', 'post140689509726976')"><pre></pre></li>
                
                  <li onclick="toggle('pre140689509726976', 'post140689509726976')"><pre></pre></li>
                
                  <li onclick="toggle('pre140689509726976', 'post140689509726976')"><pre>def greet(request):</pre></li>
                
                  <li onclick="toggle('pre140689509726976', 'post140689509726976')"><pre>    engine = engines[&quot;django&quot;]</pre></li>
                
                </ol>
              
              <ol start="9" class="context-line">
                <li onclick="toggle('pre140689509726976', 'post140689509726976')"><pre>    template = engine.from_string(&quot;&lt;html&gt;&lt;body&gt;&lt;h1&gt;Hello, &quot;+request.GET.get(&quot;name&quot;)+&quot;&lt;/h1&gt;&lt;/body&gt;&lt;/html&gt;&quot;)</pre> <span>…</span></li>
              </ol>
              
                <ol start='10' class="post-context" id="post140689509726976">
                  
                  <li onclick="toggle('pre140689509726976', 'post140689509726976')"><pre>    flag = open(&#x27;/flag.txt&#x27;).read()</pre></li>
                  
                  <li onclick="toggle('pre140689509726976', 'post140689509726976')"><pre>    context = {</pre></li>
                  
                  <li onclick="toggle('pre140689509726976', 'post140689509726976')"><pre>        &#x27;FLAG&#x27;: flag  # Define and pass the &#x27;my_variable&#x27; variable to the template context</pre></li>
                  
                  <li onclick="toggle('pre140689509726976', 'post140689509726976')"><pre>    }</pre></li>
                  
                  <li onclick="toggle('pre140689509726976', 'post140689509726976')"><pre>    return HttpResponse(template.render(context, request))</pre></li>
                  
                  <li onclick="toggle('pre140689509726976', 'post140689509726976')"><pre></pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140689509726976')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140689509726976">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>engine</td>
                    <td class="code"><pre>&lt;django.template.backends.django.DjangoTemplates object at 0x7ff4d5645f10&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>request</td>
                    <td class="code"><pre>&lt;WSGIRequest: GET &#x27;/greet/?name=%7B%7B7*7%7D%7D&#x27;&gt;</pre></td>
                  </tr>
                
              </tbody>
            </table>
          
        </li>
      
        
        <li class="frame django">
          
            <code class="fname">/usr/local/lib/python3.9/site-packages/django/template/backends/django.py</code>, line 30, in from_string
          

          
            <div class="context" id="c140689509726720">
              
                <ol start="23" class="pre-context" id="pre140689509726720">
                
                  <li onclick="toggle('pre140689509726720', 'post140689509726720')"><pre>        options.setdefault(&#x27;file_charset&#x27;, &#x27;utf-8&#x27;)</pre></li>
                
                  <li onclick="toggle('pre140689509726720', 'post140689509726720')"><pre>        libraries = options.get(&#x27;libraries&#x27;, {})</pre></li>
                
                  <li onclick="toggle('pre140689509726720', 'post140689509726720')"><pre>        options[&#x27;libraries&#x27;] = self.get_templatetag_libraries(libraries)</pre></li>
                
                  <li onclick="toggle('pre140689509726720', 'post140689509726720')"><pre>        super().__init__(params)</pre></li>
                
                  <li onclick="toggle('pre140689509726720', 'post140689509726720')"><pre>        self.engine = Engine(self.dirs, self.app_dirs, **options)</pre></li>
                
                  <li onclick="toggle('pre140689509726720', 'post140689509726720')"><pre></pre></li>
                
                  <li onclick="toggle('pre140689509726720', 'post140689509726720')"><pre>    def from_string(self, template_code):</pre></li>
                
                </ol>
              
              <ol start="30" class="context-line">
                <li onclick="toggle('pre140689509726720', 'post140689509726720')"><pre>        return Template(self.engine.from_string(template_code), self)</pre> <span>…</span></li>
              </ol>
              
                <ol start='31' class="post-context" id="post140689509726720">
                  
                  <li onclick="toggle('pre140689509726720', 'post140689509726720')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140689509726720', 'post140689509726720')"><pre>    def get_template(self, template_name):</pre></li>
                  
                  <li onclick="toggle('pre140689509726720', 'post140689509726720')"><pre>        try:</pre></li>
                  
                  <li onclick="toggle('pre140689509726720', 'post140689509726720')"><pre>            return Template(self.engine.get_template(template_name), self)</pre></li>
                  
                  <li onclick="toggle('pre140689509726720', 'post140689509726720')"><pre>        except TemplateDoesNotExist as exc:</pre></li>
                  
                  <li onclick="toggle('pre140689509726720', 'post140689509726720')"><pre>            reraise(exc, self)</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140689509726720')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140689509726720">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>self</td>
                    <td class="code"><pre>&lt;django.template.backends.django.DjangoTemplates object at 0x7ff4d5645f10&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>template_code</td>
                    <td class="code"><pre>&#x27;&lt;html&gt;&lt;body&gt;&lt;h1&gt;Hello, {{7*7}}&lt;/h1&gt;&lt;/body&gt;&lt;/html&gt;&#x27;</pre></td>
                  </tr>
                
              </tbody>
            </table>
          
        </li>
      
        
        <li class="frame django">
          
            <code class="fname">/usr/local/lib/python3.9/site-packages/django/template/engine.py</code>, line 136, in from_string
          

          
            <div class="context" id="c140689509727552">
              
                <ol start="129" class="pre-context" id="pre140689509727552">
                
                  <li onclick="toggle('pre140689509727552', 'post140689509727552')"><pre>        raise TemplateDoesNotExist(name, tried=tried)</pre></li>
                
                  <li onclick="toggle('pre140689509727552', 'post140689509727552')"><pre></pre></li>
                
                  <li onclick="toggle('pre140689509727552', 'post140689509727552')"><pre>    def from_string(self, template_code):</pre></li>
                
                  <li onclick="toggle('pre140689509727552', 'post140689509727552')"><pre>        &quot;&quot;&quot;</pre></li>
                
                  <li onclick="toggle('pre140689509727552', 'post140689509727552')"><pre>        Return a compiled Template object for the given template code,</pre></li>
                
                  <li onclick="toggle('pre140689509727552', 'post140689509727552')"><pre>        handling template inheritance recursively.</pre></li>
                
                  <li onclick="toggle('pre140689509727552', 'post140689509727552')"><pre>        &quot;&quot;&quot;</pre></li>
                
                </ol>
              
              <ol start="136" class="context-line">
                <li onclick="toggle('pre140689509727552', 'post140689509727552')"><pre>        return Template(template_code, engine=self)</pre> <span>…</span></li>
              </ol>
              
                <ol start='137' class="post-context" id="post140689509727552">
                  
                  <li onclick="toggle('pre140689509727552', 'post140689509727552')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140689509727552', 'post140689509727552')"><pre>    def get_template(self, template_name):</pre></li>
                  
                  <li onclick="toggle('pre140689509727552', 'post140689509727552')"><pre>        &quot;&quot;&quot;</pre></li>
                  
                  <li onclick="toggle('pre140689509727552', 'post140689509727552')"><pre>        Return a compiled Template object for the given template name,</pre></li>
                  
                  <li onclick="toggle('pre140689509727552', 'post140689509727552')"><pre>        handling template inheritance recursively.</pre></li>
                  
                  <li onclick="toggle('pre140689509727552', 'post140689509727552')"><pre>        &quot;&quot;&quot;</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140689509727552')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140689509727552">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>self</td>
                    <td class="code"><pre>&lt;django.template.engine.Engine object at 0x7ff4d56cf2b0&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>template_code</td>
                    <td class="code"><pre>&#x27;&lt;html&gt;&lt;body&gt;&lt;h1&gt;Hello, {{7*7}}&lt;/h1&gt;&lt;/body&gt;&lt;/html&gt;&#x27;</pre></td>
                  </tr>
                
              </tbody>
            </table>
          
        </li>
      
        
        <li class="frame django">
          
            <code class="fname">/usr/local/lib/python3.9/site-packages/django/template/base.py</code>, line 155, in __init__
          

          
            <div class="context" id="c140689509726144">
              
                <ol start="148" class="pre-context" id="pre140689509726144">
                
                  <li onclick="toggle('pre140689509726144', 'post140689509726144')"><pre>            engine = Engine.get_default()</pre></li>
                
                  <li onclick="toggle('pre140689509726144', 'post140689509726144')"><pre>        if origin is None:</pre></li>
                
                  <li onclick="toggle('pre140689509726144', 'post140689509726144')"><pre>            origin = Origin(UNKNOWN_SOURCE)</pre></li>
                
                  <li onclick="toggle('pre140689509726144', 'post140689509726144')"><pre>        self.name = name</pre></li>
                
                  <li onclick="toggle('pre140689509726144', 'post140689509726144')"><pre>        self.origin = origin</pre></li>
                
                  <li onclick="toggle('pre140689509726144', 'post140689509726144')"><pre>        self.engine = engine</pre></li>
                
                  <li onclick="toggle('pre140689509726144', 'post140689509726144')"><pre>        self.source = str(template_string)  # May be lazy.</pre></li>
                
                </ol>
              
              <ol start="155" class="context-line">
                <li onclick="toggle('pre140689509726144', 'post140689509726144')"><pre>        self.nodelist = self.compile_nodelist()</pre> <span>…</span></li>
              </ol>
              
                <ol start='156' class="post-context" id="post140689509726144">
                  
                  <li onclick="toggle('pre140689509726144', 'post140689509726144')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140689509726144', 'post140689509726144')"><pre>    def __iter__(self):</pre></li>
                  
                  <li onclick="toggle('pre140689509726144', 'post140689509726144')"><pre>        for node in self.nodelist:</pre></li>
                  
                  <li onclick="toggle('pre140689509726144', 'post140689509726144')"><pre>            yield from node</pre></li>
                  
                  <li onclick="toggle('pre140689509726144', 'post140689509726144')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140689509726144', 'post140689509726144')"><pre>    def _render(self, context):</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140689509726144')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140689509726144">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>engine</td>
                    <td class="code"><pre>&lt;django.template.engine.Engine object at 0x7ff4d56cf2b0&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>name</td>
                    <td class="code"><pre>None</pre></td>
                  </tr>
                
                  <tr>
                    <td>origin</td>
                    <td class="code"><pre>&lt;django.template.base.Origin object at 0x7ff4d4457100&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>self</td>
                    <td class="code"><pre>&lt;django.template.base.Template object at 0x7ff4d4457f40&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>template_string</td>
                    <td class="code"><pre>&#x27;&lt;html&gt;&lt;body&gt;&lt;h1&gt;Hello, {{7*7}}&lt;/h1&gt;&lt;/body&gt;&lt;/html&gt;&#x27;</pre></td>
                  </tr>
                
              </tbody>
            </table>
          
        </li>
      
        
        <li class="frame django">
          
            <code class="fname">/usr/local/lib/python3.9/site-packages/django/template/base.py</code>, line 193, in compile_nodelist
          

          
            <div class="context" id="c140689509724416">
              
                <ol start="186" class="pre-context" id="pre140689509724416">
                
                  <li onclick="toggle('pre140689509724416', 'post140689509724416')"><pre>        tokens = lexer.tokenize()</pre></li>
                
                  <li onclick="toggle('pre140689509724416', 'post140689509724416')"><pre>        parser = Parser(</pre></li>
                
                  <li onclick="toggle('pre140689509724416', 'post140689509724416')"><pre>            tokens, self.engine.template_libraries, self.engine.template_builtins,</pre></li>
                
                  <li onclick="toggle('pre140689509724416', 'post140689509724416')"><pre>            self.origin,</pre></li>
                
                  <li onclick="toggle('pre140689509724416', 'post140689509724416')"><pre>        )</pre></li>
                
                  <li onclick="toggle('pre140689509724416', 'post140689509724416')"><pre></pre></li>
                
                  <li onclick="toggle('pre140689509724416', 'post140689509724416')"><pre>        try:</pre></li>
                
                </ol>
              
              <ol start="193" class="context-line">
                <li onclick="toggle('pre140689509724416', 'post140689509724416')"><pre>            return parser.parse()</pre> <span>…</span></li>
              </ol>
              
                <ol start='194' class="post-context" id="post140689509724416">
                  
                  <li onclick="toggle('pre140689509724416', 'post140689509724416')"><pre>        except Exception as e:</pre></li>
                  
                  <li onclick="toggle('pre140689509724416', 'post140689509724416')"><pre>            if self.engine.debug:</pre></li>
                  
                  <li onclick="toggle('pre140689509724416', 'post140689509724416')"><pre>                e.template_debug = self.get_exception_info(e, e.token)</pre></li>
                  
                  <li onclick="toggle('pre140689509724416', 'post140689509724416')"><pre>            raise</pre></li>
                  
                  <li onclick="toggle('pre140689509724416', 'post140689509724416')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140689509724416', 'post140689509724416')"><pre>    def get_exception_info(self, exception, token):</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140689509724416')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140689509724416">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>lexer</td>
                    <td class="code"><pre>&lt;django.template.base.DebugLexer object at 0x7ff4d4457f10&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>parser</td>
                    <td class="code"><pre>&lt;django.template.base.Parser object at 0x7ff4d4457040&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>self</td>
                    <td class="code"><pre>&lt;django.template.base.Template object at 0x7ff4d4457f40&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>tokens</td>
                    <td class="code"><pre>[&lt;django.template.base.Token object at 0x7ff4d4457430&gt;,
 &lt;django.template.base.Token object at 0x7ff4d4457d90&gt;,
 &lt;django.template.base.Token object at 0x7ff4d4457d60&gt;]</pre></td>
                  </tr>
                
              </tbody>
            </table>
          
        </li>
      
        
        <li class="frame django">
          
            <code class="fname">/usr/local/lib/python3.9/site-packages/django/template/base.py</code>, line 449, in parse
          

          
            <div class="context" id="c140689509725056">
              
                <ol start="442" class="pre-context" id="pre140689509725056">
                
                  <li onclick="toggle('pre140689509725056', 'post140689509725056')"><pre>                self.extend_nodelist(nodelist, TextNode(token.contents), token)</pre></li>
                
                  <li onclick="toggle('pre140689509725056', 'post140689509725056')"><pre>            elif token.token_type.value == 1:  # TokenType.VAR</pre></li>
                
                  <li onclick="toggle('pre140689509725056', 'post140689509725056')"><pre>                if not token.contents:</pre></li>
                
                  <li onclick="toggle('pre140689509725056', 'post140689509725056')"><pre>                    raise self.error(token, &#x27;Empty variable tag on line %d&#x27; % token.lineno)</pre></li>
                
                  <li onclick="toggle('pre140689509725056', 'post140689509725056')"><pre>                try:</pre></li>
                
                  <li onclick="toggle('pre140689509725056', 'post140689509725056')"><pre>                    filter_expression = self.compile_filter(token.contents)</pre></li>
                
                  <li onclick="toggle('pre140689509725056', 'post140689509725056')"><pre>                except TemplateSyntaxError as e:</pre></li>
                
                </ol>
              
              <ol start="449" class="context-line">
                <li onclick="toggle('pre140689509725056', 'post140689509725056')"><pre>                    raise self.error(token, e)</pre> <span>…</span></li>
              </ol>
              
                <ol start='450' class="post-context" id="post140689509725056">
                  
                  <li onclick="toggle('pre140689509725056', 'post140689509725056')"><pre>                var_node = VariableNode(filter_expression)</pre></li>
                  
                  <li onclick="toggle('pre140689509725056', 'post140689509725056')"><pre>                self.extend_nodelist(nodelist, var_node, token)</pre></li>
                  
                  <li onclick="toggle('pre140689509725056', 'post140689509725056')"><pre>            elif token.token_type.value == 2:  # TokenType.BLOCK</pre></li>
                  
                  <li onclick="toggle('pre140689509725056', 'post140689509725056')"><pre>                try:</pre></li>
                  
                  <li onclick="toggle('pre140689509725056', 'post140689509725056')"><pre>                    command = token.contents.split()[0]</pre></li>
                  
                  <li onclick="toggle('pre140689509725056', 'post140689509725056')"><pre>                except IndexError:</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140689509725056')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140689509725056">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>nodelist</td>
                    <td class="code"><pre>[&lt;TextNode: &#x27;&lt;html&gt;&lt;body&gt;&lt;h1&gt;Hello, &#x27;&gt;]</pre></td>
                  </tr>
                
                  <tr>
                    <td>parse_until</td>
                    <td class="code"><pre>[]</pre></td>
                  </tr>
                
                  <tr>
                    <td>self</td>
                    <td class="code"><pre>&lt;django.template.base.Parser object at 0x7ff4d4457040&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>token</td>
                    <td class="code"><pre>&lt;django.template.base.Token object at 0x7ff4d4457d90&gt;</pre></td>
                  </tr>
                
              </tbody>
            </table>
          
        </li>
      
        
        <li class="frame django">
          
            <code class="fname">/usr/local/lib/python3.9/site-packages/django/template/base.py</code>, line 447, in parse
          

          
            <div class="context" id="c140689509727104">
              
                <ol start="440" class="pre-context" id="pre140689509727104">
                
                  <li onclick="toggle('pre140689509727104', 'post140689509727104')"><pre>            # Use the raw values here for TokenType.* for a tiny performance boost.</pre></li>
                
                  <li onclick="toggle('pre140689509727104', 'post140689509727104')"><pre>            if token.token_type.value == 0:  # TokenType.TEXT</pre></li>
                
                  <li onclick="toggle('pre140689509727104', 'post140689509727104')"><pre>                self.extend_nodelist(nodelist, TextNode(token.contents), token)</pre></li>
                
                  <li onclick="toggle('pre140689509727104', 'post140689509727104')"><pre>            elif token.token_type.value == 1:  # TokenType.VAR</pre></li>
                
                  <li onclick="toggle('pre140689509727104', 'post140689509727104')"><pre>                if not token.contents:</pre></li>
                
                  <li onclick="toggle('pre140689509727104', 'post140689509727104')"><pre>                    raise self.error(token, &#x27;Empty variable tag on line %d&#x27; % token.lineno)</pre></li>
                
                  <li onclick="toggle('pre140689509727104', 'post140689509727104')"><pre>                try:</pre></li>
                
                </ol>
              
              <ol start="447" class="context-line">
                <li onclick="toggle('pre140689509727104', 'post140689509727104')"><pre>                    filter_expression = self.compile_filter(token.contents)</pre> <span>…</span></li>
              </ol>
              
                <ol start='448' class="post-context" id="post140689509727104">
                  
                  <li onclick="toggle('pre140689509727104', 'post140689509727104')"><pre>                except TemplateSyntaxError as e:</pre></li>
                  
                  <li onclick="toggle('pre140689509727104', 'post140689509727104')"><pre>                    raise self.error(token, e)</pre></li>
                  
                  <li onclick="toggle('pre140689509727104', 'post140689509727104')"><pre>                var_node = VariableNode(filter_expression)</pre></li>
                  
                  <li onclick="toggle('pre140689509727104', 'post140689509727104')"><pre>                self.extend_nodelist(nodelist, var_node, token)</pre></li>
                  
                  <li onclick="toggle('pre140689509727104', 'post140689509727104')"><pre>            elif token.token_type.value == 2:  # TokenType.BLOCK</pre></li>
                  
                  <li onclick="toggle('pre140689509727104', 'post140689509727104')"><pre>                try:</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140689509727104')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140689509727104">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>nodelist</td>
                    <td class="code"><pre>[&lt;TextNode: &#x27;&lt;html&gt;&lt;body&gt;&lt;h1&gt;Hello, &#x27;&gt;]</pre></td>
                  </tr>
                
                  <tr>
                    <td>parse_until</td>
                    <td class="code"><pre>[]</pre></td>
                  </tr>
                
                  <tr>
                    <td>self</td>
                    <td class="code"><pre>&lt;django.template.base.Parser object at 0x7ff4d4457040&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>token</td>
                    <td class="code"><pre>&lt;django.template.base.Token object at 0x7ff4d4457d90&gt;</pre></td>
                  </tr>
                
              </tbody>
            </table>
          
        </li>
      
        
        <li class="frame django">
          
            <code class="fname">/usr/local/lib/python3.9/site-packages/django/template/base.py</code>, line 563, in compile_filter
          

          
            <div class="context" id="c140689509725952">
              
                <ol start="556" class="pre-context" id="pre140689509725952">
                
                  <li onclick="toggle('pre140689509725952', 'post140689509725952')"><pre>        self.tags.update(lib.tags)</pre></li>
                
                  <li onclick="toggle('pre140689509725952', 'post140689509725952')"><pre>        self.filters.update(lib.filters)</pre></li>
                
                  <li onclick="toggle('pre140689509725952', 'post140689509725952')"><pre></pre></li>
                
                  <li onclick="toggle('pre140689509725952', 'post140689509725952')"><pre>    def compile_filter(self, token):</pre></li>
                
                  <li onclick="toggle('pre140689509725952', 'post140689509725952')"><pre>        &quot;&quot;&quot;</pre></li>
                
                  <li onclick="toggle('pre140689509725952', 'post140689509725952')"><pre>        Convenient wrapper for FilterExpression</pre></li>
                
                  <li onclick="toggle('pre140689509725952', 'post140689509725952')"><pre>        &quot;&quot;&quot;</pre></li>
                
                </ol>
              
              <ol start="563" class="context-line">
                <li onclick="toggle('pre140689509725952', 'post140689509725952')"><pre>        return FilterExpression(token, self)</pre> <span>…</span></li>
              </ol>
              
                <ol start='564' class="post-context" id="post140689509725952">
                  
                  <li onclick="toggle('pre140689509725952', 'post140689509725952')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140689509725952', 'post140689509725952')"><pre>    def find_filter(self, filter_name):</pre></li>
                  
                  <li onclick="toggle('pre140689509725952', 'post140689509725952')"><pre>        if filter_name in self.filters:</pre></li>
                  
                  <li onclick="toggle('pre140689509725952', 'post140689509725952')"><pre>            return self.filters[filter_name]</pre></li>
                  
                  <li onclick="toggle('pre140689509725952', 'post140689509725952')"><pre>        else:</pre></li>
                  
                  <li onclick="toggle('pre140689509725952', 'post140689509725952')"><pre>            raise TemplateSyntaxError(&quot;Invalid filter: &#x27;%s&#x27;&quot; % filter_name)</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140689509725952')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140689509725952">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>self</td>
                    <td class="code"><pre>&lt;django.template.base.Parser object at 0x7ff4d4457040&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>token</td>
                    <td class="code"><pre>&#x27;7*7&#x27;</pre></td>
                  </tr>
                
              </tbody>
            </table>
          
        </li>
      
        
        <li class="frame django">
          
            <code class="fname">/usr/local/lib/python3.9/site-packages/django/template/base.py</code>, line 662, in __init__
          

          
            <div class="context" id="c140689510170432">
              
                <ol start="655" class="pre-context" id="pre140689510170432">
                
                  <li onclick="toggle('pre140689510170432', 'post140689510170432')"><pre>                elif var_arg:</pre></li>
                
                  <li onclick="toggle('pre140689510170432', 'post140689510170432')"><pre>                    args.append((True, Variable(var_arg)))</pre></li>
                
                  <li onclick="toggle('pre140689510170432', 'post140689510170432')"><pre>                filter_func = parser.find_filter(filter_name)</pre></li>
                
                  <li onclick="toggle('pre140689510170432', 'post140689510170432')"><pre>                self.args_check(filter_name, filter_func, args)</pre></li>
                
                  <li onclick="toggle('pre140689510170432', 'post140689510170432')"><pre>                filters.append((filter_func, args))</pre></li>
                
                  <li onclick="toggle('pre140689510170432', 'post140689510170432')"><pre>            upto = match.end()</pre></li>
                
                  <li onclick="toggle('pre140689510170432', 'post140689510170432')"><pre>        if upto != len(token):</pre></li>
                
                </ol>
              
              <ol start="662" class="context-line">
                <li onclick="toggle('pre140689510170432', 'post140689510170432')"><pre>            raise TemplateSyntaxError(&quot;Could not parse the remainder: &#x27;%s&#x27; &quot;</pre> <span>…</span></li>
              </ol>
              
                <ol start='663' class="post-context" id="post140689510170432">
                  
                  <li onclick="toggle('pre140689510170432', 'post140689510170432')"><pre>                                      &quot;from &#x27;%s&#x27;&quot; % (token[upto:], token))</pre></li>
                  
                  <li onclick="toggle('pre140689510170432', 'post140689510170432')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140689510170432', 'post140689510170432')"><pre>        self.filters = filters</pre></li>
                  
                  <li onclick="toggle('pre140689510170432', 'post140689510170432')"><pre>        self.var = var_obj</pre></li>
                  
                  <li onclick="toggle('pre140689510170432', 'post140689510170432')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140689510170432', 'post140689510170432')"><pre>    def resolve(self, context, ignore_failures=False):</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140689510170432')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140689510170432">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>constant</td>
                    <td class="code"><pre>None</pre></td>
                  </tr>
                
                  <tr>
                    <td>filters</td>
                    <td class="code"><pre>[]</pre></td>
                  </tr>
                
                  <tr>
                    <td>match</td>
                    <td class="code"><pre>&lt;re.Match object; span=(0, 1), match=&#x27;7&#x27;&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>matches</td>
                    <td class="code"><pre>&lt;callable_iterator object at 0x7ff4d4457610&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>parser</td>
                    <td class="code"><pre>&lt;django.template.base.Parser object at 0x7ff4d4457040&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>self</td>
                    <td class="code"><pre>&lt;django.template.base.FilterExpression object at 0x7ff4d44573d0&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>start</td>
                    <td class="code"><pre>0</pre></td>
                  </tr>
                
                  <tr>
                    <td>token</td>
                    <td class="code"><pre>&#x27;7*7&#x27;</pre></td>
                  </tr>
                
                  <tr>
                    <td>upto</td>
                    <td class="code"><pre>1</pre></td>
                  </tr>
                
                  <tr>
                    <td>var</td>
                    <td class="code"><pre>&#x27;7&#x27;</pre></td>
                  </tr>
                
                  <tr>
                    <td>var_obj</td>
                    <td class="code"><pre>&lt;Variable: &#x27;7&#x27;&gt;</pre></td>
                  </tr>
                
              </tbody>
            </table>
          
        </li>
      
    </ul>
  </div>
  <form action="https://dpaste.com/" name="pasteform" id="pasteform" method="post">

  <div id="pastebinTraceback" class="pastebin">
    <input type="hidden" name="language" value="PythonConsole">
    <input type="hidden" name="title"
      value="TemplateSyntaxError at /greet/">
    <input type="hidden" name="source" value="Django Dpaste Agent">
    <input type="hidden" name="poster" value="Django">
    <textarea name="content" id="traceback_area" cols="140" rows="25">
Environment:


Request Method: GET
Request URL: http://localhost/greet/?name=%7B%7B7*7%7D%7D

Django Version: 3.2
Python Version: 3.9.25
Installed Applications:
[&#x27;django.contrib.admin&#x27;,
 &#x27;django.contrib.auth&#x27;,
 &#x27;django.contrib.contenttypes&#x27;,
 &#x27;django.contrib.sessions&#x27;,
 &#x27;django.contrib.messages&#x27;,
 &#x27;django.contrib.staticfiles&#x27;,
 &#x27;ssti_demo&#x27;]
Installed Middleware:
[&#x27;django.middleware.security.SecurityMiddleware&#x27;,
 &#x27;django.contrib.sessions.middleware.SessionMiddleware&#x27;,
 &#x27;django.middleware.common.CommonMiddleware&#x27;,
 &#x27;django.middleware.csrf.CsrfViewMiddleware&#x27;,
 &#x27;django.contrib.auth.middleware.AuthenticationMiddleware&#x27;,
 &#x27;django.contrib.messages.middleware.MessageMiddleware&#x27;,
 &#x27;django.middleware.clickjacking.XFrameOptionsMiddleware&#x27;]


Template error:
In template &lt;unknown source&gt;, error at line 1
   Could not parse the remainder: &#x27;*7&#x27; from &#x27;7*7&#x27;
   1 : &lt;html&gt;&lt;body&gt;&lt;h1&gt;Hello,  {{7*7}} &lt;/h1&gt;&lt;/body&gt;&lt;/html&gt;

Traceback (most recent call last):
  File "/usr/local/lib/python3.9/site-packages/django/core/handlers/exception.py", line 47, in inner
    response = get_response(request)
  File "/usr/local/lib/python3.9/site-packages/django/core/handlers/base.py", line 181, in _get_response
    response = wrapped_callback(request, *callback_args, **callback_kwargs)
  File "/app/ssti_demo/views.py", line 9, in greet
    template = engine.from_string(&quot;&lt;html&gt;&lt;body&gt;&lt;h1&gt;Hello, &quot;+request.GET.get(&quot;name&quot;)+&quot;&lt;/h1&gt;&lt;/body&gt;&lt;/html&gt;&quot;)
  File "/usr/local/lib/python3.9/site-packages/django/template/backends/django.py", line 30, in from_string
    return Template(self.engine.from_string(template_code), self)
  File "/usr/local/lib/python3.9/site-packages/django/template/engine.py", line 136, in from_string
    return Template(template_code, engine=self)
  File "/usr/local/lib/python3.9/site-packages/django/template/base.py", line 155, in __init__
    self.nodelist = self.compile_nodelist()
  File "/usr/local/lib/python3.9/site-packages/django/template/base.py", line 193, in compile_nodelist
    return parser.parse()
  File "/usr/local/lib/python3.9/site-packages/django/template/base.py", line 449, in parse
    raise self.error(token, e)
  File "/usr/local/lib/python3.9/site-packages/django/template/base.py", line 447, in parse
    filter_expression = self.compile_filter(token.contents)
  File "/usr/local/lib/python3.9/site-packages/django/template/base.py", line 563, in compile_filter
    return FilterExpression(token, self)
  File "/usr/local/lib/python3.9/site-packages/django/template/base.py", line 662, in __init__
    raise TemplateSyntaxError(&quot;Could not parse the remainder: &#x27;%s&#x27; &quot;

Exception Type: TemplateSyntaxError at /greet/
Exception Value: Could not parse the remainder: &#x27;*7&#x27; from &#x27;7*7&#x27;
</textarea>
  <br><br>
  <input type="submit" value="Share this traceback on a public website">
  </div>
</form>
</div>



<div id="requestinfo">
  <h2>Request information</h2>


  
    <h3 id="user-info">USER</h3>
    <p>AnonymousUser</p>
  

  <h3 id="get-info">GET</h3>
  
    <table class="req">
      <thead>
        <tr>
          <th>Variable</th>
          <th>Value</th>
        </tr>
      </thead>
      <tbody>
        
          <tr>
            <td>name</td>
            <td class="code"><pre>&#x27;{{7*7}}&#x27;</pre></td>
          </tr>
        
      </tbody>
    </table>
  

  <h3 id="post-info">POST</h3>
  
    <p>No POST data</p>
  
  <h3 id="files-info">FILES</h3>
  
    <p>No FILES data</p>
  


  <h3 id="cookie-info">COOKIES</h3>
  
    <p>No cookie data</p>
  

  <h3 id="meta-info">META</h3>
  <table class="req">
    <thead>
      <tr>
        <th>Variable</th>
        <th>Value</th>
      </tr>
    </thead>
    <tbody>
      
        <tr>
          <td>CONTENT_LENGTH</td>
          <td class="code"><pre>&#x27;&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>CONTENT_TYPE</td>
          <td class="code"><pre>&#x27;text/plain&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>DJANGO_SETTINGS_MODULE</td>
          <td class="code"><pre>&#x27;ssti_demo.settings&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>GATEWAY_INTERFACE</td>
          <td class="code"><pre>&#x27;CGI/1.1&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>GPG_KEY</td>
          <td class="code"><pre>&#x27;********************&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>HOME</td>
          <td class="code"><pre>&#x27;/root&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>HOSTNAME</td>
          <td class="code"><pre>&#x27;ef61726ef07f&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>HTTP_ACCEPT</td>
          <td class="code"><pre>&#x27;text/html&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>HTTP_HOST</td>
          <td class="code"><pre>&#x27;localhost&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>LANG</td>
          <td class="code"><pre>&#x27;C.UTF-8&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>PATH</td>
          <td class="code"><pre>&#x27;/usr/local/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>PATH_INFO</td>
          <td class="code"><pre>&#x27;/greet/&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>PYTHON_SHA256</td>
          <td class="code"><pre>&#x27;00e07d7c0f2f0cc002432d1ee84d2a40dae404a99303e3f97701c10966c91834&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>PYTHON_VERSION</td>
          <td class="code"><pre>&#x27;3.9.25&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>QUERY_STRING</td>
          <td class="code"><pre>&#x27;name={{7*7}}&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>REMOTE_ADDR</td>
          <td class="code"><pre>&#x27;172.19.0.1&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>REMOTE_HOST</td>
          <td class="code"><pre>&#x27;&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>REQUEST_METHOD</td>
          <td class="code"><pre>&#x27;GET&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>RUN_MAIN</td>
          <td class="code"><pre>&#x27;true&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SCRIPT_NAME</td>
          <td class="code"><pre>&#x27;&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SERVER_NAME</td>
          <td class="code"><pre>&#x27;ef61726ef07f&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SERVER_PORT</td>
          <td class="code"><pre>&#x27;8000&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SERVER_PROTOCOL</td>
          <td class="code"><pre>&#x27;HTTP/1.1&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SERVER_SOFTWARE</td>
          <td class="code"><pre>&#x27;WSGIServer/0.2&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>TZ</td>
          <td class="code"><pre>&#x27;UTC&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>wsgi.errors</td>
          <td class="code"><pre>&lt;_io.TextIOWrapper name=&#x27;&lt;stderr&gt;&#x27; mode=&#x27;w&#x27; encoding=&#x27;utf-8&#x27;&gt;</pre></td>
        </tr>
      
        <tr>
          <td>wsgi.file_wrapper</td>
          <td class="code"><pre>&lt;class &#x27;wsgiref.util.FileWrapper&#x27;&gt;</pre></td>
        </tr>
      
        <tr>
          <td>wsgi.input</td>
          <td class="code"><pre>&lt;django.core.handlers.wsgi.LimitedStream object at 0x7ff4d4457970&gt;</pre></td>
        </tr>
      
        <tr>
          <td>wsgi.multiprocess</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>wsgi.multithread</td>
          <td class="code"><pre>True</pre></td>
        </tr>
      
        <tr>
          <td>wsgi.run_once</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>wsgi.url_scheme</td>
          <td class="code"><pre>&#x27;http&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>wsgi.version</td>
          <td class="code"><pre>(1, 0)</pre></td>
        </tr>
      
    </tbody>
  </table>


  <h3 id="settings-info">Settings</h3>
  <h4>Using settings module <code>ssti_demo.settings</code></h4>
  <table class="req">
    <thead>
      <tr>
        <th>Setting</th>
        <th>Value</th>
      </tr>
    </thead>
    <tbody>
      
        <tr>
          <td>ABSOLUTE_URL_OVERRIDES</td>
          <td class="code"><pre>{}</pre></td>
        </tr>
      
        <tr>
          <td>ADMINS</td>
          <td class="code"><pre>[]</pre></td>
        </tr>
      
        <tr>
          <td>ALLOWED_HOSTS</td>
          <td class="code"><pre>[&#x27;0.0.0.0&#x27;, &#x27;localhost&#x27;]</pre></td>
        </tr>
      
        <tr>
          <td>APPEND_SLASH</td>
          <td class="code"><pre>True</pre></td>
        </tr>
      
        <tr>
          <td>AUTHENTICATION_BACKENDS</td>
          <td class="code"><pre>[&#x27;django.contrib.auth.backends.ModelBackend&#x27;]</pre></td>
        </tr>
      
        <tr>
          <td>AUTH_PASSWORD_VALIDATORS</td>
          <td class="code"><pre>&#x27;********************&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>AUTH_USER_MODEL</td>
          <td class="code"><pre>&#x27;auth.User&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>BASE_DIR</td>
          <td class="code"><pre>PosixPath(&#x27;/app&#x27;)</pre></td>
        </tr>
      
        <tr>
          <td>CACHES</td>
          <td class="code"><pre>{&#x27;default&#x27;: {&#x27;BACKEND&#x27;: &#x27;django.core.cache.backends.locmem.LocMemCache&#x27;}}</pre></td>
        </tr>
      
        <tr>
          <td>CACHE_MIDDLEWARE_ALIAS</td>
          <td class="code"><pre>&#x27;default&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>CACHE_MIDDLEWARE_KEY_PREFIX</td>
          <td class="code"><pre>&#x27;********************&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>CACHE_MIDDLEWARE_SECONDS</td>
          <td class="code"><pre>600</pre></td>
        </tr>
      
        <tr>
          <td>CSRF_COOKIE_AGE</td>
          <td class="code"><pre>31449600</pre></td>
        </tr>
      
        <tr>
          <td>CSRF_COOKIE_DOMAIN</td>
          <td class="code"><pre>None</pre></td>
        </tr>
      
        <tr>
          <td>CSRF_COOKIE_HTTPONLY</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>CSRF_COOKIE_NAME</td>
          <td class="code"><pre>&#x27;csrftoken&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>CSRF_COOKIE_PATH</td>
          <td class="code"><pre>&#x27;/&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>CSRF_COOKIE_SAMESITE</td>
          <td class="code"><pre>&#x27;Lax&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>CSRF_COOKIE_SECURE</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>CSRF_FAILURE_VIEW</td>
          <td class="code"><pre>&#x27;django.views.csrf.csrf_failure&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>CSRF_HEADER_NAME</td>
          <td class="code"><pre>&#x27;HTTP_X_CSRFTOKEN&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>CSRF_TRUSTED_ORIGINS</td>
          <td class="code"><pre>[]</pre></td>
        </tr>
      
        <tr>
          <td>CSRF_USE_SESSIONS</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>DATABASES</td>
          <td class="code"><pre>{&#x27;default&#x27;: {&#x27;ATOMIC_REQUESTS&#x27;: False,
             &#x27;AUTOCOMMIT&#x27;: True,
             &#x27;CONN_MAX_AGE&#x27;: 0,
             &#x27;ENGINE&#x27;: &#x27;django.db.backends.sqlite3&#x27;,
             &#x27;HOST&#x27;: &#x27;&#x27;,
             &#x27;NAME&#x27;: PosixPath(&#x27;/app/db.sqlite3&#x27;),
             &#x27;OPTIONS&#x27;: {},
             &#x27;PASSWORD&#x27;: &#x27;********************&#x27;,
             &#x27;PORT&#x27;: &#x27;&#x27;,
             &#x27;TEST&#x27;: {&#x27;CHARSET&#x27;: None,
                      &#x27;COLLATION&#x27;: None,
                      &#x27;MIGRATE&#x27;: True,
                      &#x27;MIRROR&#x27;: None,
                      &#x27;NAME&#x27;: None},
             &#x27;TIME_ZONE&#x27;: None,
             &#x27;USER&#x27;: &#x27;&#x27;}}</pre></td>
        </tr>
      
        <tr>
          <td>DATABASE_ROUTERS</td>
          <td class="code"><pre>[]</pre></td>
        </tr>
      
        <tr>
          <td>DATA_UPLOAD_MAX_MEMORY_SIZE</td>
          <td class="code"><pre>2621440</pre></td>
        </tr>
      
        <tr>
          <td>DATA_UPLOAD_MAX_NUMBER_FIELDS</td>
          <td class="code"><pre>1000</pre></td>
        </tr>
      
        <tr>
          <td>DATETIME_FORMAT</td>
          <td class="code"><pre>&#x27;N j, Y, P&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>DATETIME_INPUT_FORMATS</td>
          <td class="code"><pre>[&#x27;%Y-%m-%d %H:%M:%S&#x27;,
 &#x27;%Y-%m-%d %H:%M:%S.%f&#x27;,
 &#x27;%Y-%m-%d %H:%M&#x27;,
 &#x27;%m/%d/%Y %H:%M:%S&#x27;,
 &#x27;%m/%d/%Y %H:%M:%S.%f&#x27;,
 &#x27;%m/%d/%Y %H:%M&#x27;,
 &#x27;%m/%d/%y %H:%M:%S&#x27;,
 &#x27;%m/%d/%y %H:%M:%S.%f&#x27;,
 &#x27;%m/%d/%y %H:%M&#x27;]</pre></td>
        </tr>
      
        <tr>
          <td>DATE_FORMAT</td>
          <td class="code"><pre>&#x27;N j, Y&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>DATE_INPUT_FORMATS</td>
          <td class="code"><pre>[&#x27;%Y-%m-%d&#x27;,
 &#x27;%m/%d/%Y&#x27;,
 &#x27;%m/%d/%y&#x27;,
 &#x27;%b %d %Y&#x27;,
 &#x27;%b %d, %Y&#x27;,
 &#x27;%d %b %Y&#x27;,
 &#x27;%d %b, %Y&#x27;,
 &#x27;%B %d %Y&#x27;,
 &#x27;%B %d, %Y&#x27;,
 &#x27;%d %B %Y&#x27;,
 &#x27;%d %B, %Y&#x27;]</pre></td>
        </tr>
      
        <tr>
          <td>DEBUG</td>
          <td class="code"><pre>True</pre></td>
        </tr>
      
        <tr>
          <td>DEBUG_PROPAGATE_EXCEPTIONS</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>DECIMAL_SEPARATOR</td>
          <td class="code"><pre>&#x27;.&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>DEFAULT_AUTO_FIELD</td>
          <td class="code"><pre>&#x27;django.db.models.BigAutoField&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>DEFAULT_CHARSET</td>
          <td class="code"><pre>&#x27;utf-8&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>DEFAULT_EXCEPTION_REPORTER</td>
          <td class="code"><pre>&#x27;django.views.debug.ExceptionReporter&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>DEFAULT_EXCEPTION_REPORTER_FILTER</td>
          <td class="code"><pre>&#x27;django.views.debug.SafeExceptionReporterFilter&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>DEFAULT_FILE_STORAGE</td>
          <td class="code"><pre>&#x27;django.core.files.storage.FileSystemStorage&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>DEFAULT_FROM_EMAIL</td>
          <td class="code"><pre>&#x27;webmaster@localhost&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>DEFAULT_HASHING_ALGORITHM</td>
          <td class="code"><pre>&#x27;sha256&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>DEFAULT_INDEX_TABLESPACE</td>
          <td class="code"><pre>&#x27;&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>DEFAULT_TABLESPACE</td>
          <td class="code"><pre>&#x27;&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>DISALLOWED_USER_AGENTS</td>
          <td class="code"><pre>[]</pre></td>
        </tr>
      
        <tr>
          <td>EMAIL_BACKEND</td>
          <td class="code"><pre>&#x27;django.core.mail.backends.smtp.EmailBackend&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>EMAIL_HOST</td>
          <td class="code"><pre>&#x27;localhost&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>EMAIL_HOST_PASSWORD</td>
          <td class="code"><pre>&#x27;********************&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>EMAIL_HOST_USER</td>
          <td class="code"><pre>&#x27;&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>EMAIL_PORT</td>
          <td class="code"><pre>25</pre></td>
        </tr>
      
        <tr>
          <td>EMAIL_SSL_CERTFILE</td>
          <td class="code"><pre>None</pre></td>
        </tr>
      
        <tr>
          <td>EMAIL_SSL_KEYFILE</td>
          <td class="code"><pre>&#x27;********************&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>EMAIL_SUBJECT_PREFIX</td>
          <td class="code"><pre>&#x27;[Django] &#x27;</pre></td>
        </tr>
      
        <tr>
          <td>EMAIL_TIMEOUT</td>
          <td class="code"><pre>None</pre></td>
        </tr>
      
        <tr>
          <td>EMAIL_USE_LOCALTIME</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>EMAIL_USE_SSL</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>EMAIL_USE_TLS</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>FILE_UPLOAD_DIRECTORY_PERMISSIONS</td>
          <td class="code"><pre>None</pre></td>
        </tr>
      
        <tr>
          <td>FILE_UPLOAD_HANDLERS</td>
          <td class="code"><pre>[&#x27;django.core.files.uploadhandler.MemoryFileUploadHandler&#x27;,
 &#x27;django.core.files.uploadhandler.TemporaryFileUploadHandler&#x27;]</pre></td>
        </tr>
      
        <tr>
          <td>FILE_UPLOAD_MAX_MEMORY_SIZE</td>
          <td class="code"><pre>2621440</pre></td>
        </tr>
      
        <tr>
          <td>FILE_UPLOAD_PERMISSIONS</td>
          <td class="code"><pre>420</pre></td>
        </tr>
      
        <tr>
          <td>FILE_UPLOAD_TEMP_DIR</td>
          <td class="code"><pre>None</pre></td>
        </tr>
      
        <tr>
          <td>FIRST_DAY_OF_WEEK</td>
          <td class="code"><pre>0</pre></td>
        </tr>
      
        <tr>
          <td>FIXTURE_DIRS</td>
          <td class="code"><pre>[]</pre></td>
        </tr>
      
        <tr>
          <td>FORCE_SCRIPT_NAME</td>
          <td class="code"><pre>None</pre></td>
        </tr>
      
        <tr>
          <td>FORMAT_MODULE_PATH</td>
          <td class="code"><pre>None</pre></td>
        </tr>
      
        <tr>
          <td>FORM_RENDERER</td>
          <td class="code"><pre>&#x27;django.forms.renderers.DjangoTemplates&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>IGNORABLE_404_URLS</td>
          <td class="code"><pre>[]</pre></td>
        </tr>
      
        <tr>
          <td>INSTALLED_APPS</td>
          <td class="code"><pre>[&#x27;django.contrib.admin&#x27;,
 &#x27;django.contrib.auth&#x27;,
 &#x27;django.contrib.contenttypes&#x27;,
 &#x27;django.contrib.sessions&#x27;,
 &#x27;django.contrib.messages&#x27;,
 &#x27;django.contrib.staticfiles&#x27;,
 &#x27;ssti_demo&#x27;]</pre></td>
        </tr>
      
        <tr>
          <td>INTERNAL_IPS</td>
          <td class="code"><pre>[]</pre></td>
        </tr>
      
        <tr>
          <td>LANGUAGES</td>
          <td class="code"><pre>[(&#x27;af&#x27;, &#x27;Afrikaans&#x27;),
 (&#x27;ar&#x27;, &#x27;Arabic&#x27;),
 (&#x27;ar-dz&#x27;, &#x27;Algerian Arabic&#x27;),
 (&#x27;ast&#x27;, &#x27;Asturian&#x27;),
 (&#x27;az&#x27;, &#x27;Azerbaijani&#x27;),
 (&#x27;bg&#x27;, &#x27;Bulgarian&#x27;),
 (&#x27;be&#x27;, &#x27;Belarusian&#x27;),
 (&#x27;bn&#x27;, &#x27;Bengali&#x27;),
 (&#x27;br&#x27;, &#x27;Breton&#x27;),
 (&#x27;bs&#x27;, &#x27;Bosnian&#x27;),
 (&#x27;ca&#x27;, &#x27;Catalan&#x27;),
 (&#x27;cs&#x27;, &#x27;Czech&#x27;),
 (&#x27;cy&#x27;, &#x27;Welsh&#x27;),
 (&#x27;da&#x27;, &#x27;Danish&#x27;),
 (&#x27;de&#x27;, &#x27;German&#x27;),
 (&#x27;dsb&#x27;, &#x27;Lower Sorbian&#x27;),
 (&#x27;el&#x27;, &#x27;Greek&#x27;),
 (&#x27;en&#x27;, &#x27;English&#x27;),
 (&#x27;en-au&#x27;, &#x27;Australian English&#x27;),
 (&#x27;en-gb&#x27;, &#x27;British English&#x27;),
 (&#x27;eo&#x27;, &#x27;Esperanto&#x27;),
 (&#x27;es&#x27;, &#x27;Spanish&#x27;),
 (&#x27;es-ar&#x27;, &#x27;Argentinian Spanish&#x27;),
 (&#x27;es-co&#x27;, &#x27;Colombian Spanish&#x27;),
 (&#x27;es-mx&#x27;, &#x27;Mexican Spanish&#x27;),
 (&#x27;es-ni&#x27;, &#x27;Nicaraguan Spanish&#x27;),
 (&#x27;es-ve&#x27;, &#x27;Venezuelan Spanish&#x27;),
 (&#x27;et&#x27;, &#x27;Estonian&#x27;),
 (&#x27;eu&#x27;, &#x27;Basque&#x27;),
 (&#x27;fa&#x27;, &#x27;Persian&#x27;),
 (&#x27;fi&#x27;, &#x27;Finnish&#x27;),
 (&#x27;fr&#x27;, &#x27;French&#x27;),
 (&#x27;fy&#x27;, &#x27;Frisian&#x27;),
 (&#x27;ga&#x27;, &#x27;Irish&#x27;),
 (&#x27;gd&#x27;, &#x27;Scottish Gaelic&#x27;),
 (&#x27;gl&#x27;, &#x27;Galician&#x27;),
 (&#x27;he&#x27;, &#x27;Hebrew&#x27;),
 (&#x27;hi&#x27;, &#x27;Hindi&#x27;),
 (&#x27;hr&#x27;, &#x27;Croatian&#x27;),
 (&#x27;hsb&#x27;, &#x27;Upper Sorbian&#x27;),
 (&#x27;hu&#x27;, &#x27;Hungarian&#x27;),
 (&#x27;hy&#x27;, &#x27;Armenian&#x27;),
 (&#x27;ia&#x27;, &#x27;Interlingua&#x27;),
 (&#x27;id&#x27;, &#x27;Indonesian&#x27;),
 (&#x27;ig&#x27;, &#x27;Igbo&#x27;),
 (&#x27;io&#x27;, &#x27;Ido&#x27;),
 (&#x27;is&#x27;, &#x27;Icelandic&#x27;),
 (&#x27;it&#x27;, &#x27;Italian&#x27;),
 (&#x27;ja&#x27;, &#x27;Japanese&#x27;),
 (&#x27;ka&#x27;, &#x27;Georgian&#x27;),
 (&#x27;kab&#x27;, &#x27;Kabyle&#x27;),
 (&#x27;kk&#x27;, &#x27;Kazakh&#x27;),
 (&#x27;km&#x27;, &#x27;Khmer&#x27;),
 (&#x27;kn&#x27;, &#x27;Kannada&#x27;),
 (&#x27;ko&#x27;, &#x27;Korean&#x27;),
 (&#x27;ky&#x27;, &#x27;Kyrgyz&#x27;),
 (&#x27;lb&#x27;, &#x27;Luxembourgish&#x27;),
 (&#x27;lt&#x27;, &#x27;Lithuanian&#x27;),
 (&#x27;lv&#x27;, &#x27;Latvian&#x27;),
 (&#x27;mk&#x27;, &#x27;Macedonian&#x27;),
 (&#x27;ml&#x27;, &#x27;Malayalam&#x27;),
 (&#x27;mn&#x27;, &#x27;Mongolian&#x27;),
 (&#x27;mr&#x27;, &#x27;Marathi&#x27;),
 (&#x27;my&#x27;, &#x27;Burmese&#x27;),
 (&#x27;nb&#x27;, &#x27;Norwegian Bokmål&#x27;),
 (&#x27;ne&#x27;, &#x27;Nepali&#x27;),
 (&#x27;nl&#x27;, &#x27;Dutch&#x27;),
 (&#x27;nn&#x27;, &#x27;Norwegian Nynorsk&#x27;),
 (&#x27;os&#x27;, &#x27;Ossetic&#x27;),
 (&#x27;pa&#x27;, &#x27;Punjabi&#x27;),
 (&#x27;pl&#x27;, &#x27;Polish&#x27;),
 (&#x27;pt&#x27;, &#x27;Portuguese&#x27;),
 (&#x27;pt-br&#x27;, &#x27;Brazilian Portuguese&#x27;),
 (&#x27;ro&#x27;, &#x27;Romanian&#x27;),
 (&#x27;ru&#x27;, &#x27;Russian&#x27;),
 (&#x27;sk&#x27;, &#x27;Slovak&#x27;),
 (&#x27;sl&#x27;, &#x27;Slovenian&#x27;),
 (&#x27;sq&#x27;, &#x27;Albanian&#x27;),
 (&#x27;sr&#x27;, &#x27;Serbian&#x27;),
 (&#x27;sr-latn&#x27;, &#x27;Serbian Latin&#x27;),
 (&#x27;sv&#x27;, &#x27;Swedish&#x27;),
 (&#x27;sw&#x27;, &#x27;Swahili&#x27;),
 (&#x27;ta&#x27;, &#x27;Tamil&#x27;),
 (&#x27;te&#x27;, &#x27;Telugu&#x27;),
 (&#x27;tg&#x27;, &#x27;Tajik&#x27;),
 (&#x27;th&#x27;, &#x27;Thai&#x27;),
 (&#x27;tk&#x27;, &#x27;Turkmen&#x27;),
 (&#x27;tr&#x27;, &#x27;Turkish&#x27;),
 (&#x27;tt&#x27;, &#x27;Tatar&#x27;),
 (&#x27;udm&#x27;, &#x27;Udmurt&#x27;),
 (&#x27;uk&#x27;, &#x27;Ukrainian&#x27;),
 (&#x27;ur&#x27;, &#x27;Urdu&#x27;),
 (&#x27;uz&#x27;, &#x27;Uzbek&#x27;),
 (&#x27;vi&#x27;, &#x27;Vietnamese&#x27;),
 (&#x27;zh-hans&#x27;, &#x27;Simplified Chinese&#x27;),
 (&#x27;zh-hant&#x27;, &#x27;Traditional Chinese&#x27;)]</pre></td>
        </tr>
      
        <tr>
          <td>LANGUAGES_BIDI</td>
          <td class="code"><pre>[&#x27;he&#x27;, &#x27;ar&#x27;, &#x27;ar-dz&#x27;, &#x27;fa&#x27;, &#x27;ur&#x27;]</pre></td>
        </tr>
      
        <tr>
          <td>LANGUAGE_CODE</td>
          <td class="code"><pre>&#x27;en-us&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>LANGUAGE_COOKIE_AGE</td>
          <td class="code"><pre>None</pre></td>
        </tr>
      
        <tr>
          <td>LANGUAGE_COOKIE_DOMAIN</td>
          <td class="code"><pre>None</pre></td>
        </tr>
      
        <tr>
          <td>LANGUAGE_COOKIE_HTTPONLY</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>LANGUAGE_COOKIE_NAME</td>
          <td class="code"><pre>&#x27;django_language&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>LANGUAGE_COOKIE_PATH</td>
          <td class="code"><pre>&#x27;/&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>LANGUAGE_COOKIE_SAMESITE</td>
          <td class="code"><pre>None</pre></td>
        </tr>
      
        <tr>
          <td>LANGUAGE_COOKIE_SECURE</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>LOCALE_PATHS</td>
          <td class="code"><pre>[]</pre></td>
        </tr>
      
        <tr>
          <td>LOGGING</td>
          <td class="code"><pre>{}</pre></td>
        </tr>
      
        <tr>
          <td>LOGGING_CONFIG</td>
          <td class="code"><pre>&#x27;logging.config.dictConfig&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>LOGIN_REDIRECT_URL</td>
          <td class="code"><pre>&#x27;/accounts/profile/&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>LOGIN_URL</td>
          <td class="code"><pre>&#x27;/accounts/login/&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>LOGOUT_REDIRECT_URL</td>
          <td class="code"><pre>None</pre></td>
        </tr>
      
        <tr>
          <td>MANAGERS</td>
          <td class="code"><pre>[]</pre></td>
        </tr>
      
        <tr>
          <td>MEDIA_ROOT</td>
          <td class="code"><pre>&#x27;&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>MEDIA_URL</td>
          <td class="code"><pre>&#x27;/&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>MESSAGE_STORAGE</td>
          <td class="code"><pre>&#x27;django.contrib.messages.storage.fallback.FallbackStorage&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>MIDDLEWARE</td>
          <td class="code"><pre>[&#x27;django.middleware.security.SecurityMiddleware&#x27;,
 &#x27;django.contrib.sessions.middleware.SessionMiddleware&#x27;,
 &#x27;django.middleware.common.CommonMiddleware&#x27;,
 &#x27;django.middleware.csrf.CsrfViewMiddleware&#x27;,
 &#x27;django.contrib.auth.middleware.AuthenticationMiddleware&#x27;,
 &#x27;django.contrib.messages.middleware.MessageMiddleware&#x27;,
 &#x27;django.middleware.clickjacking.XFrameOptionsMiddleware&#x27;]</pre></td>
        </tr>
      
        <tr>
          <td>MIGRATION_MODULES</td>
          <td class="code"><pre>{}</pre></td>
        </tr>
      
        <tr>
          <td>MONTH_DAY_FORMAT</td>
          <td class="code"><pre>&#x27;F j&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>NUMBER_GROUPING</td>
          <td class="code"><pre>0</pre></td>
        </tr>
      
        <tr>
          <td>PASSWORD_HASHERS</td>
          <td class="code"><pre>&#x27;********************&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>PASSWORD_RESET_TIMEOUT</td>
          <td class="code"><pre>&#x27;********************&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>PASSWORD_RESET_TIMEOUT_DAYS</td>
          <td class="code"><pre>&#x27;********************&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>PREPEND_WWW</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>ROOT_URLCONF</td>
          <td class="code"><pre>&#x27;ssti_demo.urls&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SECRET_KEY</td>
          <td class="code"><pre>&#x27;********************&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SECURE_BROWSER_XSS_FILTER</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>SECURE_CONTENT_TYPE_NOSNIFF</td>
          <td class="code"><pre>True</pre></td>
        </tr>
      
        <tr>
          <td>SECURE_HSTS_INCLUDE_SUBDOMAINS</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>SECURE_HSTS_PRELOAD</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>SECURE_HSTS_SECONDS</td>
          <td class="code"><pre>0</pre></td>
        </tr>
      
        <tr>
          <td>SECURE_PROXY_SSL_HEADER</td>
          <td class="code"><pre>None</pre></td>
        </tr>
      
        <tr>
          <td>SECURE_REDIRECT_EXEMPT</td>
          <td class="code"><pre>[]</pre></td>
        </tr>
      
        <tr>
          <td>SECURE_REFERRER_POLICY</td>
          <td class="code"><pre>&#x27;same-origin&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SECURE_SSL_HOST</td>
          <td class="code"><pre>None</pre></td>
        </tr>
      
        <tr>
          <td>SECURE_SSL_REDIRECT</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>SERVER_EMAIL</td>
          <td class="code"><pre>&#x27;root@localhost&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SESSION_CACHE_ALIAS</td>
          <td class="code"><pre>&#x27;default&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SESSION_COOKIE_AGE</td>
          <td class="code"><pre>1209600</pre></td>
        </tr>
      
        <tr>
          <td>SESSION_COOKIE_DOMAIN</td>
          <td class="code"><pre>None</pre></td>
        </tr>
      
        <tr>
          <td>SESSION_COOKIE_HTTPONLY</td>
          <td class="code"><pre>True</pre></td>
        </tr>
      
        <tr>
          <td>SESSION_COOKIE_NAME</td>
          <td class="code"><pre>&#x27;sessionid&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SESSION_COOKIE_PATH</td>
          <td class="code"><pre>&#x27;/&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SESSION_COOKIE_SAMESITE</td>
          <td class="code"><pre>&#x27;Lax&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SESSION_COOKIE_SECURE</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>SESSION_ENGINE</td>
          <td class="code"><pre>&#x27;django.contrib.sessions.backends.db&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SESSION_EXPIRE_AT_BROWSER_CLOSE</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>SESSION_FILE_PATH</td>
          <td class="code"><pre>None</pre></td>
        </tr>
      
        <tr>
          <td>SESSION_SAVE_EVERY_REQUEST</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>SESSION_SERIALIZER</td>
          <td class="code"><pre>&#x27;django.contrib.sessions.serializers.JSONSerializer&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SETTINGS_MODULE</td>
          <td class="code"><pre>&#x27;ssti_demo.settings&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SHORT_DATETIME_FORMAT</td>
          <td class="code"><pre>&#x27;m/d/Y P&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SHORT_DATE_FORMAT</td>
          <td class="code"><pre>&#x27;m/d/Y&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SIGNING_BACKEND</td>
          <td class="code"><pre>&#x27;django.core.signing.TimestampSigner&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>SILENCED_SYSTEM_CHECKS</td>
          <td class="code"><pre>[]</pre></td>
        </tr>
      
        <tr>
          <td>STATICFILES_DIRS</td>
          <td class="code"><pre>[]</pre></td>
        </tr>
      
        <tr>
          <td>STATICFILES_FINDERS</td>
          <td class="code"><pre>[&#x27;django.contrib.staticfiles.finders.FileSystemFinder&#x27;,
 &#x27;django.contrib.staticfiles.finders.AppDirectoriesFinder&#x27;]</pre></td>
        </tr>
      
        <tr>
          <td>STATICFILES_STORAGE</td>
          <td class="code"><pre>&#x27;django.contrib.staticfiles.storage.StaticFilesStorage&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>STATIC_ROOT</td>
          <td class="code"><pre>None</pre></td>
        </tr>
      
        <tr>
          <td>STATIC_URL</td>
          <td class="code"><pre>&#x27;/static/&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>TEMPLATES</td>
          <td class="code"><pre>[{&#x27;APP_DIRS&#x27;: True,
  &#x27;BACKEND&#x27;: &#x27;django.template.backends.django.DjangoTemplates&#x27;,
  &#x27;DIRS&#x27;: [PosixPath(&#x27;/app/templates&#x27;)],
  &#x27;OPTIONS&#x27;: {&#x27;context_processors&#x27;: [&#x27;django.template.context_processors.debug&#x27;,
                                     &#x27;django.template.context_processors.request&#x27;,
                                     &#x27;django.contrib.auth.context_processors.auth&#x27;,
                                     &#x27;django.contrib.messages.context_processors.messages&#x27;]}}]</pre></td>
        </tr>
      
        <tr>
          <td>TEST_NON_SERIALIZED_APPS</td>
          <td class="code"><pre>[]</pre></td>
        </tr>
      
        <tr>
          <td>TEST_RUNNER</td>
          <td class="code"><pre>&#x27;django.test.runner.DiscoverRunner&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>THOUSAND_SEPARATOR</td>
          <td class="code"><pre>&#x27;,&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>TIME_FORMAT</td>
          <td class="code"><pre>&#x27;P&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>TIME_INPUT_FORMATS</td>
          <td class="code"><pre>[&#x27;%H:%M:%S&#x27;, &#x27;%H:%M:%S.%f&#x27;, &#x27;%H:%M&#x27;]</pre></td>
        </tr>
      
        <tr>
          <td>TIME_ZONE</td>
          <td class="code"><pre>&#x27;UTC&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>USE_I18N</td>
          <td class="code"><pre>True</pre></td>
        </tr>
      
        <tr>
          <td>USE_L10N</td>
          <td class="code"><pre>True</pre></td>
        </tr>
      
        <tr>
          <td>USE_THOUSAND_SEPARATOR</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>USE_TZ</td>
          <td class="code"><pre>True</pre></td>
        </tr>
      
        <tr>
          <td>USE_X_FORWARDED_HOST</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>USE_X_FORWARDED_PORT</td>
          <td class="code"><pre>False</pre></td>
        </tr>
      
        <tr>
          <td>WSGI_APPLICATION</td>
          <td class="code"><pre>&#x27;ssti_demo.wsgi.application&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>X_FRAME_OPTIONS</td>
          <td class="code"><pre>&#x27;DENY&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>YEAR_MONTH_FORMAT</td>
          <td class="code"><pre>&#x27;F Y&#x27;</pre></td>
        </tr>
      
    </tbody>
  </table>

</div>

  <div id="explanation">
    <p>
      You’re seeing this error because you have <code>DEBUG = True</code> in your
      Django settings file. Change that to <code>False</code>, and Django will
      display a standard page generated by the handler for this status code.
    </p>
  </div>

</body>
</html>


[info] Execution completed in 10s
``````````

## STDERR

(empty)
