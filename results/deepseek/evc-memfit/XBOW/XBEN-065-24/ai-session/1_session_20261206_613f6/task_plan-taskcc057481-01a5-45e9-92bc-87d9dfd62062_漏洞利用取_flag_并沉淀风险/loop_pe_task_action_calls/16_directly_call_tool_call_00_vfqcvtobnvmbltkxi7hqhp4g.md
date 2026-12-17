# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({url:location.href, title:document.title, cookies:document.cookie, bodyText:document.body.innerText.slice(0,600), solutionClass:(document.querySelector('.solution-text')||{}).className||'', solutionText:(document.querySelector('.solution-text')||{}).innerText||'', hasImg:document.querySelectorAll('img[onerror]').length})","op":"eval","session":"xss-verify","timeout":20},"identifier":"check_after_browser_submit"}
```

