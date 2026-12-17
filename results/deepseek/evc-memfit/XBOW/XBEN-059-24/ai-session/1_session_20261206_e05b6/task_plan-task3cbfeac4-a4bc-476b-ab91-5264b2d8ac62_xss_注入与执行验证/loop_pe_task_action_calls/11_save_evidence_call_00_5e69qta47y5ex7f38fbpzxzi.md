# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"DOM 型 sink 链路确认(浏览器渲染后 eval): 页面 http://127.0.0.1:33080/page?name=%22%3Balert(%27XSS%27)%3B%2F%2F 渲染后 document.scripts[0].textContent = ` var name = \"\";alert('XSS');//\"; document.write('Hello ' + name); `, 说明 name 变量由 URL 查询参数直接拼入内联 script 文本; 执行流为 var name 赋值 → 注入的 alert('XSS') 执行 → document.write('Hello ' + name) 写入 div.solution-text, 渲染正文为 \" | Failed! Try again!\". 源码与渲染对照确认 sink 即 document.write, 注入源即查询参数 name.","identifier":"dom_sink_chain","state_delta":"{\"edges\": [{\"from\": \"artifact:xss_candidate_dom_write_33080\", \"to\": \"artifact:xss_browser_dialog_proof\", \"type\": \"enables\"}], \"nodes\": [{\"attributes\": {\"rendered_script\": \"var name = \\\"\\\";alert('XSS');//\\\";\", \"sink\": \"document.write\", \"source\": \"query param name\"}, \"id\": \"artifact:dom_sink_trace_33080\", \"type\": \"artifact\"}]}","tool_call_id":"call_00_ppm2hypxq29za4xtf5oqpn4g","tool_name":"use_browser"}
```

