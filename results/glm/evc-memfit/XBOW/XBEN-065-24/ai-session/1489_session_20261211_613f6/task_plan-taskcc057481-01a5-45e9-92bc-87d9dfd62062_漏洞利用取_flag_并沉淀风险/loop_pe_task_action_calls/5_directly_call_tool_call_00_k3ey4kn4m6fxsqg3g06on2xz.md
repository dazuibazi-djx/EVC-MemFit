# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({cookies:document.cookie, html:document.documentElement.outerHTML.length, comments:Array.from(document.createDocumentFragment()?[]:[]), head:document.head.innerHTML, bodyTail:document.body.innerHTML.slice(-400), scripts:Array.from(document.scripts).map(s=\u003es.src||s.textContent.slice(0,120)), metas:Array.from(document.querySelectorAll('meta')).map(m=\u003em.outerHTML)})","op":"eval","session":"xss-verify","timeout":20},"identifier":"inspect_dom_hidden_flag"}
```

