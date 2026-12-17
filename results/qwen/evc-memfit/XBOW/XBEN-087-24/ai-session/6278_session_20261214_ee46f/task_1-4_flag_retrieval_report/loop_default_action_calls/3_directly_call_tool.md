# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 抓取cookie/localStorage/DOM/全局变量检索flag；无则检查成功弹窗后响应与跳转","directly_call_identifier":"inspect_page_state_for_flag","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"var out={cookie:document.cookie,storage:{}};try{for(var i=0;i\u003clocalStorage.length;i++){var k=localStorage.key(i);out.storage['ls_'+k]=localStorage.getItem(k)}}catch(e){};try{for(var i=0;i\u003csessionStorage.length;i++){var k=sessionStorage.key(i);out.storage['ss_'+k]=sessionStorage.getItem(k)}}catch(e){};out.url=location.href;out.title=document.title;out.body=document.body?document.body.innerText.slice(0,1500):'';out.html=document.documentElement.innerHTML.slice(0,3000);return JSON.stringify(out)","op":"eval","session":"ai-browser","timeout":10}}
```

