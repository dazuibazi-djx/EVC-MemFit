# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, try XSS setting cookie then re-fetching page to see if server behavior changes","directly_call_identifier":"browser_xss_set_cookie_check","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){var r={};try{document.cookie='session=flag_test;path=/';var x=new XMLHttpRequest();x.open('GET','/page',false);x.send();r.after_cookie_set=x.responseText.substring(0,300);r.cookie_val=document.cookie;}catch(e){r.err=e.message;}try{var x2=new XMLHttpRequest();x2.open('GET','/page?name=hello',false);x2.send();r.with_cookie_name=x2.responseText.substring(0,200);}catch(e){r.err2=e.message;}try{var x3=new XMLHttpRequest();x3.open('GET','/page?name=hello',false);x3.setRequestHeader('Cookie','');x3.send();r.no_cookie_name=x3.responseText.substring(0,200);}catch(e){r.err3=e.message;}return JSON.stringify(r);})()","op":"eval","session":"ai-browser","timeout":20}}
```

