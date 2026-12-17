# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 落档XSS/HPP/UA/Referer全部负向结果

## Params

```json
{"@action":"output_evidence","evidence":"## 新增待测试列表\n\n无。本任务4类向量全部执行完毕且结果明确。\n\n## XSS渲染确认(V1)\n\n- **主体**: POST /wifi_settings ssid字段 → GET /wifi_settings\n- **动作**: 5种XSS payload (`\u003cscript\u003ealert(1)\u003c/script\u003e`、`\u003csvg/onload=alert(1)\u003e`、`\"\u003e\u003cscript\u003ealert(1)\u003c/script\u003e`、`onerror=alert(1)//`、`\u003cimg src=x onerror=alert(1)\u003e`)写入后GET读取\n- **观测**: 全部返回5040B，与基线完全一致，payload字符串不在响应中出现\n- **控制含义**: ssid值不渲染到任何页面，存储型XSS不可行（与1-16 V7 UNIQUE_MARKER测试交叉验证一致）\n\n## 隐藏GET参数穷举(V2)\n\n- **主体**: /login、/wifi_settings\n- **动作**: 各25种高频参数(flag=1/get_flag/show_flag/source/cmd/command/exec/page/file/include/url/redirect/token/key/debug_session/show_password/role/act/mode/type/lang/format/jsonp/callback/json)\n- **观测**: 全部返回基线大小(login=3090B, wifi=5040B)，无任何长度差异\n- **控制含义**: 不存在通过GET参数触发的隐藏功能或SSRF回显\n\n## HPP参数污染(V3)\n\n- **主体**: /admin_panel GET query\n- **动作**: 6种HPP组合测试\n- **观测**: `?debug=false\u0026debug=true`返回5601B(同基线)，确认Werkzeug `'debug' in request.args`为键存在性检查而非值匹配；`?flag=a\u0026flag=b`返回5293B(-308B)，因无debug键不触发session泄露\n- **控制含义**: HPP不改变debug行为逻辑，无绕过可能\n\n## User-Agent/Referer对debug行为影响(V4)\n\n- **主体**: GET /admin_panel?debug=true\n- **动作**: 10种Header变体(UA=curl/python-requests/Googlebot、Referer=admin_panel/dashboard、X-Requested-With=XHR、Accept=json、X-Debug=true、Cookie含debug、Authorization Bearer admin)\n- **观测**: 全部返回5601B，与无特殊Header时一致\n- **控制含义**: debug行为不受请求头影响，无条件性数据暴露\n\n## /login?debug=true Session泄露(V5)\n\n- **主体**: GET /login?debug=true 携带有效session\n- **动作**: 携带test session访问login端点加debug参数\n- **观测**: 返回3398B(+308B从login基线3090B)，含password_hash字段（同admin_panel debug泄露）\n- **控制含义**: debug=true全局生效，/login也泄露session结构；已作为cybersecurity-risk落库(1-8)，此处为端点覆盖确认","human_readable_thought":"落档XSS/HPP/UA/Referer全部负向结果","identifier":"xss_hpp_ua_referer_evidence","next_movements":[{"content":"XSS不渲染确认+50GET参数无diff+HPP键存在性确认+UA/Referer无影响+/login debug泄露确认","id":"xss_hpp_ua_referer_1-18","op":"done"}]}
```

