# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({html: document.querySelector('form.box-form').innerHTML.slice(-300), imgs: Array.from(document.images).map(function(i){return i.outerHTML}), scripts: document.querySelectorAll('script').length, bodyLen: document.body.innerHTML.length})","op":"eval","session":"xss-verify"},"identifier":"eval_img_path_dom_confirm"}
```

