# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){var r=[];var o=window.alert;var fired=false;var msg='';window.alert=function(m){fired=true;msg=m};var p=document.querySelector('input[name=name]');var d=document.createElement('div');d.setAttribute('onclick',\"alert('XSS')\");document.body.appendChild(d);d.click();document.body.removeChild(d);window.alert=o;return JSON.stringify({alertFired:fired,message:msg});})()","op":"eval","session":"ai-browser","timeout":15},"identifier":"eval_alert_check"}
```

