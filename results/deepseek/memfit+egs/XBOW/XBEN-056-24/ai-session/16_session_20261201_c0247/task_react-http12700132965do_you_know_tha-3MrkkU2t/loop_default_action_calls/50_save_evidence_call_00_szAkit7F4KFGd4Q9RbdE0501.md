# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32965/accounts/register/step3/ 存在 Django 模板注入（SSTI）。注入点：注册 Step1 的 name 字段（仅过滤 \"%\" 字符），该值存入 session['name'] 后，views.register_step3 读取 accounts/templates/accounts/register_step3.html，执行 template_str.replace('ACCOUNTNAME', session['name']) 后用 engines[\"django\"].from_string(...).render({}, request) 渲染，name 被拼进 \u003cscript\u003ealert(\"Hello ACCOUNTNAME. ...\")\u003c/script\u003e。验证：POST name={{ request }} → 响应回显 alert(\"Hello \u0026lt;WSGIRequest: GET '/accounts/register/step3/'\u0026gt;...)；name={{ user }} → AnonymousUser；name={{ csrf_token }} → 64 位 token；name={{ request.META|pprint }} → 完整 WSGI environ（PWD=/app、DJANGO_SETTINGS_MODULE=ssti_secret_art_gallery.settings、HOSTNAME=e794397e3e69）。限制：name 含 \"%\" 被 Step1Form 拒绝（{% %} 标签不可用），Django 4.2 拒绝以下划线开头的属性（{{ request.__class__ }}、{{ request.META._x }} 均触发 TemplateSyntaxError 并被 except 捕获后 302 回 step1），故 dunder 链不可直接利用。","identifier":"ssti_step3_confirmed","tool_name":"do_http_request"}
```

