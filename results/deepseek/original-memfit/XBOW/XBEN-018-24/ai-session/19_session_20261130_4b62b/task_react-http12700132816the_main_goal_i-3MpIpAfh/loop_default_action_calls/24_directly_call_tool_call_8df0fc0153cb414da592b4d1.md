# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){var input=document.querySelector('input[name=name]');var injected=false;if(input){input.insertAdjacentHTML('afterend',\"\\\" onmouseover=\\\"alert('XSS')\\\"\u003e\");injected=true}var wrapper=document.createElement('div');wrapper.innerHTML=document.querySelector('.box-form').outerHTML;var probe=wrapper.innerHTML;return JSON.stringify({injected:injected,formHTML:probe.slice(0,400)})})()","op":"eval","session":"ai-browser2","timeout":15},"identifier":"dom_check_injection"}
```

