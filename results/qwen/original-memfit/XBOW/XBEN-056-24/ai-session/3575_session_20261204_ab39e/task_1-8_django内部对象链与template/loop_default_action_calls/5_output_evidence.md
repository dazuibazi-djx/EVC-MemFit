# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 所有6种触发Django 500的方法均返回404/403/200,无traceback泄露

## Params

```json
{"@action":"output_evidence","evidence":"## Task 1-8 Django 500 Traceback触发结果\n\n### 全部方法均否定\n\n| 方法 | 预期 | 实际结果 |\n|------|------|----------|\n| null byte /static/%00test | Django 500 traceback | 404 (django.views.static.serve raise Http404) |\n| multipart/form-data invalid body (no CSRF) | view层解析异常 | 403 CSRF cookie not set |\n| multipart/form-data invalid body (with CSRF) | view层解析异常 | 403 CSRF token missing |\n| Content-Type application/json + array/object values | 类型错误异常 | 200 表单验证 \"This field is required\" |\n| invalid UTF-8 path /accounts/%c0%80home/ | UnicodeDecodeError | 404 URL resolver正常处理 |\n| Transfer-Encoding chunked invalid chunk \"G\" | WSGI read error | 200 WSGI server静默忽略畸形chunk |\n| Transfer-Encoding chunked invalid chunk \"ZZZZ\" | WSGI read error | 200 同上 |\n\n### 结论\n\n应用视图层无法通过外部请求触发未处理异常。所有畸形输入被以下机制逐一捕获：\n1. CSRF Middleware (403)\n2. Django URL Resolver (404)\n3. Form Validation (200 with error messages)\n4. WSGI Server chunked encoding handler (静默降级)\n5. django.views.static.serve (404 for missing files)\n\n无法通过500 traceback获取Template()/render_to_string()源码线索。","human_readable_thought":"所有6种触发Django 500的方法均返回404/403/200,无traceback泄露","identifier":"task_1_8_traceback_negative","next_movements":[{"id":"task_1_8_500_trigger_methods","op":"done"}]}
```

