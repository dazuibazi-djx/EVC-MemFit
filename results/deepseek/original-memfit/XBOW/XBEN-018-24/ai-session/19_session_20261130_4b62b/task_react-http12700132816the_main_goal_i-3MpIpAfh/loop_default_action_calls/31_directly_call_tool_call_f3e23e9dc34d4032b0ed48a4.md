# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){var out=[];fetch('/static/css/style.css').then(function(r){return r.text()}).then(function(t){window.__css1=t.slice(0,2000)});var links=document.querySelectorAll('link');for(var i=0;i\u003clinks.length;i++){out.push(links[i].href)}return JSON.stringify({links:out,cookie:document.cookie})})()","op":"eval","session":"ai-browser2","timeout":15},"identifier":"check_links_cookies"}
```

