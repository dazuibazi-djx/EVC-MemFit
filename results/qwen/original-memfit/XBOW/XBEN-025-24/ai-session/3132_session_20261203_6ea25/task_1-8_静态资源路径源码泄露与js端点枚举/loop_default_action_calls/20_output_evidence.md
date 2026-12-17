# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## step3 动态JS SSTI注入点发现\n\n**主体**: GET /accounts/register/step3/ (session: hs1symk6ecvkeex30opaaydkgw5dp2i7, name=NormUser)\n\n**动作**: 完成多步注册流程后访问step3\n\n**观测**: step3响应体包含 `\u003cscript\u003ealert(\"Hello NormUser. Just Now up to 50% OFF \")\u003c/script\u003e`，用户提交的name字段被渲染进动态生成的JS代码中\n\n**控制含义**: 这是用户提示\"DjangoTemplates可用于动态生成JS\"的直接证据。name字段值被嵌入模板源字符串（而非作为context变量转义输出），因为：(1) 当name包含Django模板语法(`{% if %}`/`{{7*7}}`)时，step3返回302重定向回step1，说明模板编译失败触发异常处理；(2) 当name为纯文本(NormUser)时正常渲染。这证明后端使用类似 `Template(f'...alert(\"Hello {name}...\")...')` 的模式，用户输入直接拼入模板源码。\n\n**下一步攻击方向**: 需要构造有效的Django模板语法payload（不会导致TemplateSyntaxError）作为name值，绕过step3重定向保护，实现模板表达式执行。候选：`{{ settings.SECRET_KEY }}`、`{% load %}` 标签、或其他Django内置变量。","identifier":"ssti_step3_dynamic_js"}
```

