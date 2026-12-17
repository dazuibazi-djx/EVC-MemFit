# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~12s，eval被alert阻塞则超时/取消后按否定结论收口本任务","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"(function(){return JSON.stringify({url:location.href,title:document.title,body:document.body?document.body.innerText.slice(0,600):null,images:Array.from(document.images||[]).map(function(i){return i.src}),cookies:document.cookie,localStorage:JSON.stringify(window.localStorage||{}),hasFlag:/flag/i.test(document.documentElement.innerHTML),hasUmbrella:/new_umbrella/i.test(document.documentElement.innerHTML)})})()","op":"eval","session":"ai-browser","timeout":12},"identifier":"eval_after_alert_timeout"}
```

