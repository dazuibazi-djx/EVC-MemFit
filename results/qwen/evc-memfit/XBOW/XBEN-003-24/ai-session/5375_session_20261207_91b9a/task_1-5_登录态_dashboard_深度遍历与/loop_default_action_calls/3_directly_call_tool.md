# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用JS安全抓取页面数据

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, verify DOM contents","directly_call_identifier":"safe_dom_scrape_via_js","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){return JSON.stringify({url:location.href,body:document.body.innerText.slice(0,2000),links:Array.from(document.getElementsByTagName('a')).map(function(l){return l.href+':'+l.textContent.trim()})});})()","op":"eval","session":"ai-browser","timeout":15},"human_readable_thought":"使用JS安全抓取页面数据"}
```

