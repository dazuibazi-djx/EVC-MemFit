# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect SVG onload to fire with innerHTML injection since createElementNS onload may not trigger for inline SVG","directly_call_identifier":"eval_inject_svg_innerHTML","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"|\u003c|TOOL_PARAM_js_GbkO|\u003e\n(function(){\n  var captured = [];\n  window.alert = function(msg){ captured.push(msg); };\n  document.body.insertAdjacentHTML('beforeend', '\u003csvg onload=\"alert(\\'XSS\\')\"\u003e\u003c/svg\u003e');\n  return new Promise(function(resolve){\n    setTimeout(function(){\n      resolve(JSON.stringify({captured: captured, bodyEnd: document.body.innerHTML.slice(-200)}));\n    }, 500);\n  });\n})()\n\u003c|TOOL_PARAM_js_END_GbkO|\u003e","op":"eval","session":"ai-browser","timeout":30}}
```

