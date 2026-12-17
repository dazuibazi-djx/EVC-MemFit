# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({body: document.body.innerHTML.slice(0,600), iframes: document.querySelectorAll('iframe').length, imgs: Array.from(document.images).map(function(i){return i.outerHTML})})","op":"eval","session":"xss-verify"},"identifier":"browser_eval_dom_after_iframe"}
```

