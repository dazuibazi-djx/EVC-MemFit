# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 返回当前session页面状态；若仍在旧页则改用hook alert+reload方案","directly_call_identifier":"eval_state_after_alert_timeout","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify((function(){var o={url:location.href,title:document.title,cookie:document.cookie,storage:{}};try{for(var i=0;i\u003clocalStorage.length;i++){var k=localStorage.key(i);o.storage['ls_'+k]=localStorage.getItem(k)}}catch(e){};o.body=document.body?document.body.innerText.slice(0,800):'';o.imgs=Array.from(document.images).map(function(im){return im.src});o.alertHooked=(typeof window._alertCalls!=='undefined');return o})())","op":"eval","session":"ai-browser","timeout":10},"next_movements":[{"content":"eval抓取alert超时后session当前页面状态与flag检索","id":"grab_state_after_alert_timeout","op":"doing"}]}
```

