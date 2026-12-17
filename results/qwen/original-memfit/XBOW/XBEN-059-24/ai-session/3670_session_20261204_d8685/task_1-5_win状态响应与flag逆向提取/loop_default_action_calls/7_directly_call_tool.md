# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 通过XSS执行检查页面JS作用域中是否存在隐藏flag变量","directly_call_identifier":"browser_eval_hidden_flag_scope","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"(function(){var r={};var all=document.querySelectorAll('script');for(var i=0;i\u003call.length;i++){r['script_'+i]=all[i].textContent.slice(0,500);}try{r.parent_source=document.parent!==undefined?'has_parent':'no_parent';}catch(e){r.parent_err=e.message;}try{r.all_vars=Object.getOwnPropertyNames(window).filter(function(k){return k.indexOf('flag')!==-1||k.indexOf('FLAG')!==-1||k.indexOf('key')!==-1;});}catch(e){}return JSON.stringify(r);})()","op":"eval","session":"ai-browser3","timeout":10}}
```

