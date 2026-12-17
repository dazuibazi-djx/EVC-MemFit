# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 从/profile点击/gettheflag链接看是否有不同行为","directly_call_identifier":"browser_navigate_gettheflag_from_profile","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"\u003c|TOOL_PARAM_js_wUTC|\u003e(function(){var links=document.querySelectorAll('a');var result=[];for(var i=0;i\u003clinks.length;i++){result.push({href:links[i].href,text:links[i].textContent.trim(),display:getComputedStyle(links[i]).display});}return JSON.stringify({url:location.href,body:document.body.innerHTML,links:result});})()\u003c|TOOL_PARAM_js_END_wUTC|\u003e","op":"eval","session":"ai-browser","timeout":30}}
```

