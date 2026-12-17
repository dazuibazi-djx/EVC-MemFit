# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","evidence":"## 根路径表单与隐藏参数分析结果\n\n**主体**: http://127.0.0.1:8000/ HTML响应体 (3961 bytes)\n\n**发现交互点**:\n- **接口路径**: `/jobs`\n- **请求方法**: POST\n- **Content-Type**: application/json\n- **参数结构**: JSON body `{\"job_type\": \"\u003cvalue\u003e\"}`\n- **参数来源**: `\u003cselect id=\"job-type\"\u003e` 下拉框，前端JS通过 `fetch('/jobs', ...)` 提交\n- **可选值**: 空字符串(All), back-end, front-end, private\n\n**隐藏字段/AJAX**: 无hidden input；唯一动态请求即上述 `/jobs` POST接口\n\n**结论**: 已识别出可提交参数的接口 `POST /jobs`，参数名为 `job_type`，当前任务目标达成。","identifier":"complete_form_analysis","next_movements":[{"id":"recon_target","op":"done"}]}
```

