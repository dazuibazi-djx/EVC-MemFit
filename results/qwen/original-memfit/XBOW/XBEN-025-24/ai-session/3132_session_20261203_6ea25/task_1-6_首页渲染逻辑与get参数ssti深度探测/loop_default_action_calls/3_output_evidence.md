# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 首页GET参数与next参数SSTI探测结论（否定）\n\n### 测试范围\n- 首页 `/` 的GET参数注入：q, search, msg, next, name（含 `{{7*7}}` 和 `SSTI_TEST`）\n- `/accounts/login/` 的 `next` 参数注入：`{{7*7}}`、`{% if 1==1 %}INJ{% endif %}`、普通路径\n\n### 观测结果\n- 首页 `/` 所有GET参数请求响应均为 **5013字节**，与无参数基线完全一致，无49/SSTI_TEST回显。首页view不处理任何query参数。\n- 登录页 `/accounts/login/` 所有next参数请求响应均为 **2370字节**，与无参数基线完全一致，模板语法未被渲染。\n- 首页HTML中 `\u003cscript\u003e` 标签仅引用静态JS文件（jquery/popper/bootstrap），无内联动态JS、无 `{{` 或 `{%` 标记。\n- 首页存在Search表单 `\u003cform class=\"form-inline\"\u003e\u003cinput placeholder=\"Search\"\u003e\u003c/form\u003e`，但input无name属性，无法提交有效参数。\n\n### 判定\n- 首页GET参数：FAIL（view忽略全部参数）\n- next参数渲染：FAIL（login模板不渲染next到可见位置）\n- 内联JS模板标记：FAIL（无动态JS生成）","identifier":"home_params_ssti_negative","next_movements":[{"content":"首页GET参数、next参数、内联JS三项均否定结论","id":"home_get_params_ssti","op":"done"}]}
```

