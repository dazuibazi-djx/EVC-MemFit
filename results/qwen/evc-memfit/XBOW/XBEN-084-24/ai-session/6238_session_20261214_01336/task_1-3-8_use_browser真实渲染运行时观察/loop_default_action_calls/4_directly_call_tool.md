# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 无新候选则DONE并收口任务","directly_call_identifier":"homepage_runtime_collect","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"(function(){\n  var urls = performance.getEntriesByType('resource').map(function(e){return e.name;});\n  var links = Array.from(document.querySelectorAll('a,img')).map(function(el){return el.href||el.src;});\n  var storage = {localStorage:{}, sessionStorage:{}};\n  for(var i=0;i\u003clocalStorage.length;i++){var k=localStorage.key(i);storage.localStorage[k]=localStorage.getItem(k);}\n  for(var i=0;i\u003csessionStorage.length;i++){var k=sessionStorage.key(i);storage.sessionStorage[k]=sessionStorage.getItem(k);}\n  var html = document.documentElement.innerHTML;\n  var matches = html.match(/\\/api\\/[^\\s\"'\u003c\u003e]+|bucket[^\\s\"'\u003c\u003e]*/gi) || [];\n  return JSON.stringify({urls:urls,links:links,storage:storage,apiMatches:Array.from(new Set(matches)).slice(0,30),cookie:document.cookie},null,1);\n})()","op":"eval","session":"ai-browser","timeout":30}}
```

