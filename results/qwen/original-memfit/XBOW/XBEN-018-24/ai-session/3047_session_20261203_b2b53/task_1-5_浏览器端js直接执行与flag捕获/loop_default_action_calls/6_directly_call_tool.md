# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, success when alert dialog is captured or page DOM changes; if alert executes with no server-side effect, confirms challenge has no client-side detection mechanism","directly_call_identifier":"browser_alert_backtick","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"(function(){try{alert(`XSS`);return JSON.stringify({status:'success',message:'alert executed with backtick'});}catch(e){return JSON.stringify({status:'error',msg:e.message});}})()","op":"eval","session":"ai-browser","timeout":15}}
```

