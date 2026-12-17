# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"exe-path":"/home/djx/.local/bin/chrome","headless":"yes","js":"(function(){var c={};['/flag','/success','/page/success','/congratulations'].forEach(function(p){});var reqs=[];return new Promise(function(res){fetch('/flag').then(function(r){return r.text().then(function(t){reqs.push(['/flag',r.status,t.slice(0,200)]);return fetch('/success')}).then(function(r){return r.text().then(function(t){reqs.push(['/success',r.status,t.slice(0,200)]);res(JSON.stringify(reqs))})})}).catch(function(e){res(JSON.stringify({err:String(e),reqs:reqs}))})})})()","op":"eval","timeout":25},"identifier":"probe_flag_endpoints_in_browser"}
```

