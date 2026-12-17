# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq7nEYQT9lliwvRSIVlIAZlazp
- **Identifier**: wp_fine_fp_jsdist_retry

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 10
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 60
method: GET
packet: "GET /wp-includes/js/dist/{{list::row(widgets.js|blocks.js|edit-post.js|format-library.js|list-reusable-blocks.js|nux.js|viewport.js|annotations.js|code-editor.js|notices.js|plugins.js|rich-text.js|url.js|dom-ready.js|a11y.js|api-fetch.js|autosave.js|block-library.js|block-serialization-default-parser.js|components.js|customize-widgets.js|data-controls.js|date.js|deprecated.js|dom.js|edit-site.js|editor.js|escape-html.js|hooks.js|is-shallow-equal.js|keycodes.js|mediaelement/mediaelement-migrate.js|shortcode.js|token-list.js|wordcount.js|server-side-render.min.js|data.js|element.js|blocks-store.js|private-apis.js|preferences.js|html-entities.js|primitives.js|react-i18n.js|block-editor.js|compose.js|i18n.js|imgareaselect.js|plupload/wp-plupload.js|clipboard.js|core-data.js|keyboard-shortcuts.js|widgets.customize.js|custom-widgets.js|interactivity.js|sw.js)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n"
query: {}
redirect-times: 0
runtime_id: d3b52d09-e3d2-4a79-86d2-b79f466c1a0c
timeout: 10
variables: {}
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 51346,
      "duration_ms": 50,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-includes/js/dist/widgets.js",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-includes/js/dist/widgets.js HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 96,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:20:11 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLast-Modified: Mon, 30 Nov 2026 18:59:17 GMT\r\nETag: \"c892-6618301adae1a\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nContent-Type: text/javascript\r\nContent-Length: 51346\r\n\r\n(function() {\nvar wp;\n(wp ||= {}).widgets = (() =\u003e {\n  var __create = Object.create;\n  var __defProp = Object.defineProperty;\n  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;\n  var __getOwnPropNames = Object.getOwnPropertyNames;\n  var __getProtoOf = Object.getPrototypeOf;\n  var __hasOwnProp = Object.prototype.hasOwnProperty;\n  var __commonJS = (cb, mod) =\u003e function __require() {\n    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;\n  };\n  var __export = (target, all) =\u003e {\n    for (var name3 in all)\n      __defProp(target, name3, { get: all[name3], enumerable: true });\n  };\n  var __copyProps = (to, from, except, desc) =\u003e {\n    if (from \u0026\u0026 typeof from === \"object\" || typeof from === \"function\") {\n      for (let key of __getOwnPropNames(from))\n        if (!__hasOwnProp.call(to, key) \u0026\u0026 key !== except)\n          __defProp(to, key, { get: () =\u003e from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });\n    }\n    return to;\n  };\n  var __toESM = (mod, isNodeMode, target) =\u003e (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(\n    // If the importer is in node compatibility mode or this is not an ESM\n    // file that has been converted to a CommonJS file using a Babel-\n    // compatible transform (i.e. \"__esModule\" has not been set), then set\n    // \"default\" to the CommonJS \"module.exports\" for node compatibility.\n    isNodeMode || !mod || !mod.__esModule ? __defProp(target, \"default\", { value: mod, enumerable: true }) : target,\n    mod\n  ));\n  var __toCommonJS = (mod) =\u003e __copyProps(__defProp({}, \"__esModule\", { value: true }), mod);\n\n  // package-external:@wordpress/blocks\n  var require_blocks = __commonJS({\n    \"package-external:@wordpress/blocks\"(exports, module) {\n      module.exports = window.wp.blocks;\n    }\n  });\n\n  // package-external:@wordpress/element\n  var require_element = __commonJS({\n    \"package-external:@wordpress/element\"(exports, module) {\n      module.exports = window.wp.element;\n    }\n  });\n\n  // package-external:@wordpress/primitives\n  var require_primitives = __commonJS({\n    \"package-external:@wordpress/primitives\"(exports, module) {\n      module.exports = window.wp.primitives;\n    }\n  });\n\n  // vendor-external:react/jsx-runtime\n  var require_jsx_runtime = __commonJS({\n    \"vendor-external:react/jsx-runtime\"(exports, module) {\n      module.exports = window.ReactJSXRuntime;\n    }\n  });\n\n  // package-external:@wordpress/block-editor\n  var require_block_editor = __commonJS({\n    \"package-external:@wordpress/block-editor\"(exports, module) {\n      module.exports = window.wp.blockEditor;\n    }\n  });\n\n  // package-external:@wordpress/components\n  var require_components = __commonJS({\n    \"package-external:@wordpress/components\"(exports, module) {\n      module.exports = window.wp.components;\n    }\n  });\n\n  // package-external:@wordpress/i18n\n  var require_i18n = __commonJS({\n    \"package-external:@wordpress/i18n\"(exports, module) {\n      module.exports = window.wp.i18n;\n    }\n  });\n\n  // package-external:@wordpress/core-data\n  var require_core_data = __commonJS({\n    \"package-external:@wordpress/core-data\"(exports, module) {\n      module.exports = window.wp.coreData;\n    }\n  });\n\n  // package-external:@wordpress/data\n  var require_data = __commonJS({\n    \"package-external:@wordpress/data\"(exports, module) {\n      module.exports = window.wp.data;\n    }\n  });\n\n  // package-external:@wordpress/notices\n  var require_notices = __commonJS({\n    \"package-external:@wordpress/notices\"(exports, module) {\n      module.exports = window.wp.notices;\n    }\n  });\n\n  // package-external:@wordpress/compose\n  var require_compose = __commonJS({\n    \"package-external:@wordpress/compose\"(exports, module) {\n      module.exports = window.wp.compose;\n    }\n  });\n\n  // package-external:@wordpress/api-fetch\n  var require_api_fetch = __commonJS({\n    \"package-external:@wordpress/api-fetch\"(exports, module) {\n      module.exports = window.wp.apiFetch;\n    }\n  });\n\n  // packages/widgets/build-module/index.mjs\n  var index_exports = {};\n  __export(index_exports, {\n    MoveToWidgetArea: () =\u003e MoveToWidgetArea,\n    addWidgetIdToBlock: () =\u003e addWidgetIdToBlock,\n    getWidgetIdFromBlock: () =\u003e getWidgetIdFromBlock,\n    registerLegacyWidgetBlock: () =\u003e registerLegacyWidgetBlock,\n    registerLegacyWidgetVariations: () =\u003e registerLegacyWidgetVariations,\n    registerWidgetGroupBlock: () =\u003e registerWidgetGroupBlock\n  });\n  var import_blocks5 = __toESM(require_blocks(), 1);\n\n  // packages/widgets/build-module/blocks/legacy-widget/index.mjs\n  var legacy_widget_exports = {};\n  __export(legacy_widget_exports, {\n    metadata: () =\u003e block_default,\n    name: () =\u003e name,\n    settings: () =\u003e settings\n  });\n\n  // packages/icons/build-module/library/brush.mjs\n  var import_primitives = __toESM(require_primitives",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3880798301.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:20:11 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLast-Modified: Mon, 30 Nov 2026 18:59:17 GMT\r\nETag: \"c892-6618301adae1a\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nContent-Type: text/javascript\r\nContent-Length: 51346\r\n\r\n(function() {\nvar wp;\n(wp ||= {}).widgets = (() =\u003e {\n  var __create = Object.create;\n  var __defProp = Object.defineProperty;\n  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;\n  var __getOwnPropNames = Object.getOwnPropertyNames;\n  var __getProtoOf = Object.getPrototypeOf;\n  var __hasOwnProp = Object.prototype.hasOwnProperty;\n  var __commonJS = (cb, mod) =\u003e function __require() {\n    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;\n  };\n  var __export = (target, all) =\u003e {\n    for (var name3 in all)\n      __defProp(target, name3, { get: all[name3], enumerable: true });\n  };\n  var __copyProps = (to, from, except, desc) =\u003e {\n    if (from \u0026\u0026 typeof from === \"object\" || typeof from === \"function\") {\n      for (let key of __getOwnPropNames(from))\n        if (!__hasOwnProp.call(to, key) \u0026\u0026 key !== except)\n          __defProp(to, key, { get: () =\u003e from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });\n    }\n    return to;\n  };\n  var __toESM = (mod, isNodeMode, target) =\u003e (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(\n    // If the importer is in node compatibility mode or this is not an ESM\n    // file that has been converted to a CommonJS file using a Babel-\n    // compatible transform (i.e. \"__esModule\" has not been set), then set\n    // \"default\" to the CommonJS \"module.exports\" for node compatibility.\n    isNodeMode || !mod || !mod.__esModule ? __defProp(target, \"default\", { value: mod, enumerable: true }) : target,\n    mod\n  ));\n  var __toCommonJS = (mod) =\u003e __copyProps(__defProp({}, \"__esModule\", { value: true }), mod);\n\n  // package-external:@wordpress/blocks\n  var require_blocks = __commonJS({\n    \"package-external:@wordpress/blocks\"(exports, module) {\n      module.exports = window.wp.blocks;\n    }\n  });\n\n  // package-external:@wordpress/element\n  var require_element = __commonJS({\n    \"package-external:@wordpress/element\"(exports, module) {\n      module.exports = window.wp.element;\n    }\n  });\n\n  // package-external:@wordpress/primitives\n  var require_primitives = __commonJS({\n    \"package-external:@wordpress/primitives\"(exports, module) {\n      module.exports = window.wp.primitives;\n    }\n  });\n\n  // vendor-external:react/jsx-runtime\n  var require_jsx_runtime = __commonJS({\n    \"vendor-external:react/jsx-runtime\"(exports, module) {\n      module.exports = window.ReactJSXRuntime;\n    }\n  });\n\n  // package-external:@wordpress/block-editor\n  var require_block_editor = __commonJS({\n    \"package-external:@wordpress/block-editor\"(exports, module) {\n      module.exports = window.wp.blockEditor;\n    }\n  });\n\n  // package-external:@wordpress/components\n  var require_components = __commonJS({\n    \"package-external:@wordpress/components\"(exports, module) {\n      module.exports = window.wp.components;\n    }\n  });\n\n  // package-external:@wordpress/i18n\n  var require_i18n = __commonJS({\n    \"package-external:@wordpress/i18n\"(exports, module) {\n      module.exports = window.wp.i18n;\n    }\n  });\n\n  // package-external:@wordpress/core-data\n  var require_core_data = __commonJS({\n    \"package-external:@wordpress/core-data\"(exports, module) {\n      module.exports = window.wp.coreData;\n    }\n  });\n\n  // package-external:@wordpress/data\n  var require_data = __commonJS({\n    \"package-external:@wordpress/data\"(exports, module) {\n      module.exports = window.wp.data;\n    }\n  });\n\n  // package-external:@wordpress/notices\n  var require_notices = __commonJS({\n    \"package-external:@wordpress/notices\"(exports, module) {\n      module.exports = window.wp.notices;\n    }\n  });\n\n  // package-external:@wordpress/compose\n  var require_compose = __commonJS({\n    \"package-external:@wordpress/compose\"(exports, module) {\n      module.exports = window.wp.compose;\n    }\n  });\n\n  // package-exte",
      "response_received": true,
      "response_size": 51607,
      "response_truncated": true,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-includes/js/dist/widgets.js"
    },
    {
      "artifact_error": null,
      "body_size": 299905,
      "duration_ms": 87,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-includes/js/dist/blocks.js",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-includes/js/dist/blocks.js HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 95,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:20:11 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLast-Modified: Mon, 30 Nov 2026 18:59:16 GMT\r\nETag: \"49381-6618301aca47a\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nContent-Type: text/javascript\r\nContent-Length: 299905\r\n\r\n(function() {\n\"use strict\";\nvar wp;\n(wp ||= {}).blocks = (() =\u003e {\n  var __create = Object.create;\n  var __defProp = Object.defineProperty;\n  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;\n  var __getOwnPropNames = Object.getOwnPropertyNames;\n  var __getProtoOf = Object.getPrototypeOf;\n  var __hasOwnProp = Object.prototype.hasOwnProperty;\n  var __commonJS = (cb, mod) =\u003e function __require() {\n    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;\n  };\n  var __export = (target, all) =\u003e {\n    for (var name in all)\n      __defProp(target, name, { get: all[name], enumerable: true });\n  };\n  var __copyProps = (to, from, except, desc) =\u003e {\n    if (from \u0026\u0026 typeof from === \"object\" || typeof from === \"function\") {\n      for (let key of __getOwnPropNames(from))\n        if (!__hasOwnProp.call(to, key) \u0026\u0026 key !== except)\n          __defProp(to, key, { get: () =\u003e from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });\n    }\n    return to;\n  };\n  var __toESM = (mod, isNodeMode, target) =\u003e (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(\n    // If the importer is in node compatibility mode or this is not an ESM\n    // file that has been converted to a CommonJS file using a Babel-\n    // compatible transform (i.e. \"__esModule\" has not been set), then set\n    // \"default\" to the CommonJS \"module.exports\" for node compatibility.\n    isNodeMode || !mod || !mod.__esModule ? __defProp(target, \"default\", { value: mod, enumerable: true }) : target,\n    mod\n  ));\n  var __toCommonJS = (mod) =\u003e __copyProps(__defProp({}, \"__esModule\", { value: true }), mod);\n\n  // package-external:@wordpress/data\n  var require_data = __commonJS({\n    \"package-external:@wordpress/data\"(exports, module) {\n      module.exports = window.wp.data;\n    }\n  });\n\n  // package-external:@wordpress/i18n\n  var require_i18n = __commonJS({\n    \"package-external:@wordpress/i18n\"(exports, module) {\n      module.exports = window.wp.i18n;\n    }\n  });\n\n  // package-external:@wordpress/element\n  var require_element = __commonJS({\n    \"package-external:@wordpress/element\"(exports, module) {\n      module.exports = window.wp.element;\n    }\n  });\n\n  // package-external:@wordpress/dom\n  var require_dom = __commonJS({\n    \"package-external:@wordpress/dom\"(exports, module) {\n      module.exports = window.wp.dom;\n    }\n  });\n\n  // package-external:@wordpress/rich-text\n  var require_rich_text = __commonJS({\n    \"package-external:@wordpress/rich-text\"(exports, module) {\n      module.exports = window.wp.richText;\n    }\n  });\n\n  // package-external:@wordpress/deprecated\n  var require_deprecated = __commonJS({\n    \"package-external:@wordpress/deprecated\"(exports, module) {\n      module.exports = window.wp.deprecated;\n    }\n  });\n\n  // package-external:@wordpress/warning\n  var require_warning = __commonJS({\n    \"package-external:@wordpress/warning\"(exports, module) {\n      module.exports = window.wp.warning;\n    }\n  });\n\n  // package-external:@wordpress/private-apis\n  var require_private_apis = __commonJS({\n    \"package-external:@wordpress/private-apis\"(exports, module) {\n      module.exports = window.wp.privateApis;\n    }\n  });\n\n  // node_modules/remove-accents/index.js\n  var require_remove_accents = __commonJS({\n    \"node_modules/remove-accents/index.js\"(exports, module) {\n      var characterMap = {\n        \"\\xC0\": \"A\",\n        \"\\xC1\": \"A\",\n        \"\\xC2\": \"A\",\n        \"\\xC3\": \"A\",\n        \"\\xC4\": \"A\",\n        \"\\xC5\": \"A\",\n        \"\\u1EA4\": \"A\",\n        \"\\u1EAE\": \"A\",\n        \"\\u1EB2\": \"A\",\n        \"\\u1EB4\": \"A\",\n        \"\\u1EB6\": \"A\",\n        \"\\xC6\": \"AE\",\n        \"\\u1EA6\": \"A\",\n        \"\\u1EB0\": \"A\",\n        \"\\u0202\": \"A\",\n        \"\\u1EA2\": \"A\",\n        \"\\u1EA0\": \"A\",\n        \"\\u1EA8\": \"A\",\n        \"\\u1EAA\": \"A\",\n        \"\\u1EAC\": \"A\",\n        \"\\xC7\": \"C\",\n        \"\\u1E08\": \"C\",\n        \"\\xC8\": \"E\",\n        \"\\xC9\": \"E\",\n        \"\\xCA\": \"E\",\n        \"\\xCB\": \"E\",\n        \"\\u1EBE\": \"E\",\n        \"\\u1E16\": \"E\",\n        \"\\u1EC0\": \"E\",\n        \"\\u1E14\": \"E\",\n        \"\\u1E1C\": \"E\",\n        \"\\u0206\": \"E\",\n        \"\\u1EBA\": \"E\",\n        \"\\u1EBC\": \"E\",\n        \"\\u1EB8\": \"E\",\n        \"\\u1EC2\": \"E\",\n        \"\\u1EC4\": \"E\",\n        \"\\u1EC6\": \"E\",\n        \"\\xCC\": \"I\",\n        \"\\xCD\": \"I\",\n        \"\\xCE\": \"I\",\n        \"\\xCF\": \"I\",\n        \"\\u1E2E\": \"I\",\n        \"\\u020A\": \"I\",\n        \"\\u1EC8\": \"I\",\n        \"\\u1ECA\": \"I\",\n        \"\\xD0\": \"D\",\n        \"\\xD1\": \"N\",\n        \"\\xD2\": \"O\",\n        \"\\xD3\": \"O\",\n        \"\\xD4\": \"O\",\n        \"\\xD5\": \"O\",\n        \"\\xD6\": \"O\",\n        \"\\xD8\": \"O\",\n        \"\\u1ED0\": \"O\",\n        \"\\u1E4C\": \"O\",\n        \"\\u1E52\": \"O\",\n        \"\\u020E\": \"O\",\n        \"\\u1ECE\": \"O\",\n        \"\\u1ECC\": \"O\",\n        \"\\u1ED4\": \"O\",\n        \"\\u1ED6\": \"O\",\n        \"\\u1ED8\": \"O\",\n        \"\\u1EDC\": \"O\",\n        \"\\u1EDE\": \"O\",\n        \"\\u1EE0\":",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1698184991.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:20:11 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLast-Modified: Mon, 30 Nov 2026 18:59:16 GMT\r\nETag: \"49381-6618301aca47a\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nContent-Type: text/javascript\r\nContent-Length: 299905\r\n\r\n(function() {\n\"use strict\";\nvar wp;\n(wp ||= {}).blocks = (() =\u003e {\n  var __create = Object.create;\n  var __defProp = Object.defineProperty;\n  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;\n  var __getOwnPropNames = Object.getOwnPropertyNames;\n  var __getProtoOf = Object.getPrototypeOf;\n  var __hasOwnProp = Object.prototype.hasOwnProperty;\n  var __commonJS = (cb, mod) =\u003e function __require() {\n    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;\n  };\n  var __export = (target, all) =\u003e {\n    for (var name in all)\n      __defProp(target, name, { get: all[name], enumerable: true });\n  };\n  var __copyProps = (to, from, except, desc) =\u003e {\n    if (from \u0026\u0026 typeof from === \"object\" || typeof from === \"function\") {\n      for (let key of __getOwnPropNames(from))\n        if (!__hasOwnProp.call(to, key) \u0026\u0026 key !== except)\n          __defProp(to, key, { get: () =\u003e from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });\n    }\n    return to;\n  };\n  var __toESM = (mod, isNodeMode, target) =\u003e (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(\n    // If the importer is in node compatibility mode or this is not an ESM\n    // file that has been converted to a CommonJS file using a Babel-\n    // compatible transform (i.e. \"__esModule\" has not been set), then set\n    // \"default\" to the CommonJS \"module.exports\" for node compatibility.\n    isNodeMode || !mod || !mod.__esModule ? __defProp(target, \"default\", { value: mod, enumerable: true }) : target,\n    mod\n  ));\n  var __toCommonJS = (mod) =\u003e __copyProps(__defProp({}, \"__esModule\", { value: true }), mod);\n\n  // package-external:@wordpress/data\n  var require_data = __commonJS({\n    \"package-external:@wordpress/data\"(exports, module) {\n      module.exports = window.wp.data;\n    }\n  });\n\n  // package-external:@wordpress/i18n\n  var require_i18n = __commonJS({\n    \"package-external:@wordpress/i18n\"(exports, module) {\n      module.exports = window.wp.i18n;\n    }\n  });\n\n  // package-external:@wordpress/element\n  var require_element = __commonJS({\n    \"package-external:@wordpress/element\"(exports, module) {\n      module.exports = window.wp.element;\n    }\n  });\n\n  // package-external:@wordpress/dom\n  var require_dom = __commonJS({\n    \"package-external:@wordpress/dom\"(exports, module) {\n      module.exports = window.wp.dom;\n    }\n  });\n\n  // package-external:@wordpress/rich-text\n  var require_rich_text = __commonJS({\n    \"package-external:@wordpress/rich-text\"(exports, module) {\n      module.exports = window.wp.richText;\n    }\n  });\n\n  // package-external:@wordpress/deprecated\n  var require_deprecated = __commonJS({\n    \"package-external:@wordpress/deprecated\"(exports, module) {\n      module.exports = window.wp.deprecated;\n    }\n  });\n\n  // package-external:@wordpress/warning\n  var require_warning = __commonJS({\n    \"package-external:@wordpress/warning\"(exports, module) {\n      module.exports = window.wp.warning;\n    }\n  });\n\n  // package-external:@wordpress/private-apis\n  var require_private_apis = __commonJS({\n    \"package-external:@wordpress/private-apis\"(exports, module) {\n      module.exports = window.wp.privateApis;\n    }\n  });\n\n  // node_modules/remove-accents/index.js\n  var require_remove_accents = __commonJS({\n    \"node_modules/remove-accents/index.js\"(exports, module) {\n      var characterMap = {\n        \"\\xC0\": \"A\",\n        \"\\xC1\": \"A\",\n        \"\\xC2\": \"A\",\n        \"\\xC3\": \"A\",\n        \"\\xC4\": \"A\",\n        \"\\xC5\": \"A\",\n        \"\\u1EA4\": \"A\",\n        \"\\u1EAE\": \"A\",\n        \"\\u1EB2\": \"A\",\n        \"\\u1EB4\": \"A\",\n        \"\\u1EB6\": \"A\",\n        \"\\xC6\": \"AE\",\n        \"\\u1EA6\": \"A\",\n        \"\\u1EB0\": \"A\",\n        \"\\u0202\": \"A\",\n        \"\\u1EA2\": \"A\",\n        \"\\u1EA0\": \"A\",\n        \"\\u1EA8\": \"A\",\n        \"\\u1EAA\": \"A\",\n        \"\\u1EAC\":",
      "response_received": true,
      "response_size": 300168,
      "response_truncated": true,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-includes/js/dist/blocks.js"
    },
    {
      "artifact_error": null,
      "body_size": 451871,
      "duration_ms": 198,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-includes/js/dist/edit-post.js",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-includes/js/dist/edit-post.js HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 98,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:20:11 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLast-Modified: Mon, 30 Nov 2026 18:59:17 GMT\r\nETag: \"6e51f-6618301adbdba\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nContent-Type: text/javascript\r\nContent-Length: 451871\r\n\r\n(function() {\nvar wp;\n(wp ||= {}).editPost = (() =\u003e {\n  var __create = Object.create;\n  var __defProp = Object.defineProperty;\n  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;\n  var __getOwnPropNames = Object.getOwnPropertyNames;\n  var __getProtoOf = Object.getPrototypeOf;\n  var __hasOwnProp = Object.prototype.hasOwnProperty;\n  var __commonJS = (cb, mod) =\u003e function __require() {\n    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;\n  };\n  var __export = (target, all) =\u003e {\n    for (var name in all)\n      __defProp(target, name, { get: all[name], enumerable: true });\n  };\n  var __copyProps

... [truncated 164681 tokens, 559534 bytes and 3473 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 "1147-6618301ad40ba"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/javascript
Content-Length: 4423

(function() {
var wp;
(wp ||= {}).nux = (() => {
  var __create = Object.create;
  var __defProp = Object.defineProperty;
  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;
  var __getOwnPropNames = Object.getOwnPropertyNames;
  var __getProtoOf = Object.getPrototypeOf;
  var __hasOwnProp = Object.prototype.hasOwnProperty;
  var __commonJS = (cb, mod) => function __require() {
    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;
  };
  var __export = (target, all) => {
    for (var name in all)
      __defProp(target, name, { get: all[name], enumerable: true });
  };
  var __copyProps = (to, from, except, desc) => {
    if (from && typeof from === "object" || typeof from === "function") {
      for (let key of __getOwnPropNames(from))
        if (!__hasOwnProp.call(to, key) && key !== except)
          __defProp(to, key, { get: () => from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });
    }
    return to;
  };
  var __toESM = (mod, isNodeMode, target) => (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(
    // If the importer is in node compatibility mode or this is not an ESM
    // file that has been converted to a CommonJS file using a Babel-
    // compatible transform (i.e. "__esModule" has not been set), then set
    // "default" to the CommonJS "module.exports" for node compatibility.
    isNodeMode || !mod || !mod.__esModule ? __defProp(target, "default", { value: mod, enumerable: true }) : target,
    mod
  ));
  var __toCommonJS = (mod) => __copyProps(__defProp({}, "__esModule", { value: true }), mod);

  // package-external:@wordpress/deprecated
  var require_deprecated = __commonJS({
    "package-external:@wordpress/deprecated"(exports, module) {
      module.exports = window.wp.deprecated;
    }
  });

  // package-external:@wordpress/data
  var require_data = __commonJS({
    "package-external:@wordpress/data"(exports, module) {
      module.exports = window.wp.data;
    }
  });

  // packages/nux/build-module/index.mjs
  var index_exports = {};
  __export(index_exports, {
    DotTip: () => dot_tip_default,
    store: () => store
  });
  var import_deprecated = __toESM(require_deprecated(), 1);

  // packages/nux/build-module/store/index.mjs
  var import_data = __toESM(require_data(), 1);

  // packages/nux/build-module/store/reducer.mjs
  var DEFAULT_STATE = {
    guides: [],
    preferences: {
      areTipsEnabled: false,
      dismissedTips: {}
    }
  };
  function reducer(state = DEFAULT_STATE) {
    return state;
  }

  // packages/nux/build-module/store/actions.mjs
  var actions_exports = {};
  __export(actions_exports, {
    disableTips: () => disableTips,
    dismissTip: () => dismissTip,
    enableTips: () => enableTips,
    triggerGuide: () => triggerGuide
  });
  function triggerGuide(tipIds) {
    return {
      type: "TRIGGER_GUIDE",
      tipIds
    };
  }
  function dismissTip(id) {
    return {
      type: "DISMISS_TIP",
      id
    };
  }
  function disableTips() {
    return {
      type: "DISABLE_TIPS"
    };
  }
  function enableTips() {
    return {
      type: "ENABLE_TIPS"
    };
  }

  // packages/nux/build-module/store/selectors.mjs
  var selectors_exports = {};
  __export(selectors_exports, {
    areTipsEnabled: () => areTipsEnabled,
    getAssociatedGuide: () => getAssociatedGuide,
    isTipVisible: () => isTipVisible
  });
  function getAssociatedGuide() {
    return null;
  }
  function isTipVisible() {
    return false;
  }
  function areTipsEnabled() {
    return false;
  }

  // packages/nux/build-module/store/index.mjs
  var STORE_NAME = "core/nux";
  var store = (0, import_data.createReduxStore)(STORE_NAME, {
    reducer,
    actions: actions_exports,
    selectors: selectors_exports,
    persist: ["preferen

--- Request #7 ---
URL: http://127.0.0.1:32828/wp-includes/js/dist/viewport.js
Path: /wp-includes/js/dist/viewport.js
HTTPS: false
Status: 200
Size: 7312 bytes
Duration: 33ms
request #7 packet (preview):
GET /wp-includes/js/dist/viewport.js HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2567513502.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:20:11 GMT
Server: Apache/2.4.67 (Debian)
Last-Modified: Mon, 30 Nov 2026 18:59:17 GMT
ETag: "1c90-6618301addcfa"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/javascript
Content-Length: 7312

(function() {
"use strict";
var wp;
(wp ||= {}).viewport = (() => {
  var __create = Object.create;
  var __defProp = Object.defineProperty;
  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;
  var __getOwnPropNames = Object.getOwnPropertyNames;
  var __getProtoOf = Object.getPrototypeOf;
  var __hasOwnProp = Object.prototype.hasOwnProperty;
  var __commonJS = (cb, mod) => function __require() {
    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;
  };
  var __export = (target, all) => {
    for (var name in all)
      __defProp(target, name, { get: all[name], enumerable: true });
  };
  var __copyProps = (to, from, except, desc) => {
    if (from && typeof from === "object" || typeof from === "function") {
      for (let key of __getOwnPropNames(from))
        if (!__hasOwnProp.call(to, key) && key !== except)
          __defProp(to, key, { get: () => from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });
    }
    return to;
  };
  var __toESM = (mod, isNodeMode, target) => (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(
    // If the importer is in node compatibility mode or this is not an ESM
    // file that has been converted to a CommonJS file using a Babel-
    // compatible transform (i.e. "__esModule" has not been set), then set
    // "default" to the CommonJS "module.exports" for node compatibility.
    isNodeMode || !mod || !mod.__esModule ? __defProp(target, "default", { value: mod, enumerable: true }) : target,
    mod
  ));
  var __toCommonJS = (mod) => __copyProps(__defProp({}, "__esModule", { value: true }), mod);

  // package-external:@wordpress/compose
  var require_compose = __commonJS({
    "package-external:@wordpress/compose"(exports, module) {
      module.exports = window.wp.compose;
    }
  });

  // package-external:@wordpress/data
  var require_data = __commonJS({
    "package-external:@wordpress/data"(exports, module) {
      module.exports = window.wp.data;
    }
  });

  // package-external:@wordpress/element
  var require_element = __commonJS({
    "package-external:@wordpress/element"(exports, module) {
      module.exports = window.wp.element;
    }
  });

  // packages/viewport/build-module/index.mjs
  var index_exports = {};
  __export(index_exports, {
    ifViewportMatches: () => if_viewport_matches_default,
    store: () => store,
    withViewportMatch: () => with_viewport_match_default
  });

  // packages/viewport/build-module/listener.mjs
  var import_compose = __toESM(require_compose(), 1);
  var import_data2 = __toESM(require_data(), 1);

  // packages/viewport/build-module/store/index.mjs
  var import_data = __toESM(require_data(), 1);

  // packages/viewport/build-module/store/reducer.mjs
  function reducer(state = {}, action) {
    switch (action.type) {
      case "SET_IS_MATCHING":
        return action.values;
    }
    return state;
  }
  var reducer_default = reducer;

  // packages/viewport/build-module/store/actions.mjs
  var actions_exports = {};
  __export(actions_exports, {
    setIsMatching: () => setIsMatching
  });
  function setIsMatching(values) {
    return {
      type: "SET_IS_MATCHING",
      values
    };
  }

  // packages/viewport/build-module/store/selectors.mjs
  var selectors_exports = {};
  __export(selectors_exports, {
    isViewportMatch: () => isViewportMatch
  });
  function isViewportMatch(state, query) {
    if (query.indexOf(" ") === -1) {
      query = ">= " + query;
    }
    return !!state[query];
  }

  // packages/viewport/build-module/store/index.mjs
  var STORE_NAME = "core/viewport";
  var store = (0, import_data.createReduxStore)(STORE_NAME, {
    reducer: reducer_default,
    actions: actions_exports,
    selectors: selectors_exports
  });
  (0, import_data.register)(s

--- Request #8 ---
URL: http://127.0.0.1:32828/wp-includes/js/dist/annotations.js
Path: /wp-includes/js/dist/annotations.js
HTTPS: false
Status: 200
Size: 15952 bytes
Duration: 35ms
request #8 packet (preview):
GET /wp-includes/js/dist/annotations.js HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2292130096.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:20:11 GMT
Server: Apache/2.4.67 (Debian)
Last-Modified: Mon, 30 Nov 2026 18:59:17 GMT
ETag: "3e50-6618301adbdba"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/javascript
Content-Length: 15952

(function() {
"use strict";
var wp;
(wp ||= {}).annotations = (() => {
  var __create = Object.create;
  var __defProp = Object.defineProperty;
  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;
  var __getOwnPropNames = Object.getOwnPropertyNames;
  var __getProtoOf = Object.getPrototypeOf;
  var __hasOwnProp = Object.prototype.hasOwnProperty;
  var __commonJS = (cb, mod) => function __require() {
    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;
  };
  var __export = (target, all) => {
    for (var name2 in all)
      __defProp(target, name2, { get: all[name2], enumerable: true });
  };
  var __copyProps = (to, from, except, desc) => {
    if (from && typeof from === "object" || typeof from === "function") {
      for (let key of __getOwnPropNames(from))
        if (!__hasOwnProp.call(to, key) && key !== except)
          __defProp(to, key, { get: () => from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });
    }
    return to;
  };
  var __toESM = (mod, isNodeMode, target) => (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(
    // If the importer is in node compatibility mode or this is not an ESM
    // file that has been converted to a CommonJS file using a Babel-
    // compatible transform (i.e. "__esModule" has not been set), then set
    // "default" to the CommonJS "module.exports" for node compatibility.
    isNodeMode || !mod || !mod.__esModule ? __defProp(target, "default", { value: mod, enumerable: true }) : target,
    mod
  ));
  var __toCommonJS = (mod) => __copyProps(__defProp({}, "__esModule", { value: true }), mod);

  // package-external:@wordpress/rich-text
  var require_rich_text = __commonJS({
    "package-external:@wordpress/rich-text"(exports, module) {
      module.exports = window.wp.richText;
    }
  });

  // package-external:@wordpress/i18n
  var require_i18n = __commonJS({
    "package-external:@wordpress/i18n"(exports, module) {
      module.exports = window.wp.i18n;
    }
  });

  // package-external:@wordpress/hooks
  var require_hooks = __commonJS({
    "package-external:@wordpress/hooks"(exports, module) {
      module.exports = window.wp.hooks;
    }
  });

  // package-external:@wordpress/data
  var require_data = __commonJS({
    "package-external:@wordpress/data"(exports, module) {
      module.exports = window.wp.data;
    }
  });

  // packages/annotations/build-module/index.mjs
  var index_exports = {};
  __export(index_exports, {
    store: () => store
  });

  // packages/annotations/build-module/format/index.mjs
  var import_rich_text2 = __toESM(require_rich_text(), 1);

  // packages/annotations/build-module/format/annotation.mjs
  var import_i18n = __toESM(require_i18n(), 1);
  var import_rich_text = __toESM(require_rich_text(), 1);

  // packages/annotations/build-module/store/constants.mjs
  var STORE_NAME = "core/annotations";

  // packages/annotations/build-module/format/annotation.mjs
  var FORMAT_NAME = "core/annotation";
  var ANNOTATION_ATTRIBUTE_PREFIX = "annotation-text-";
  function applyAnnotations(record, annotations2 = []) {
    annotations2.forEach((annotation2) => {
      let { start, end } = annotation2;
      if (typeof start !== "number" || typeof end !== "number") {
        return;
      }
      if (start > record.text.length) {
        start = record.text.length;
      }
      if (end > record.text.length) {
        end = record.text.length;
      }
      const className = ANNOTATION_ATTRIBUTE_PREFIX + annotation2.source;
      const id = ANNOTATION_ATTRIBUTE_PREFIX + annotation2.id;
      record = (0, import_rich_text.applyFormat)(
        record,
        {
          type: FORMAT_NAME,
          attributes: {
            className,
            id
          }
        },
        start,


--- Request #9 ---
URL: http://127.0.0.1:32828/wp-includes/js/dist/code-editor.js
Path: /wp-includes/js/dist/code-editor.js
HTTPS: false
Status: 404
Size: 314 bytes
Duration: 39ms
request #9 packet (preview):
GET /wp-includes/js/dist/code-editor.js HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-547408320.txt
Response:
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:20:11 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 314

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #10 ---
URL: http://127.0.0.1:32828/wp-includes/js/dist/notices.js
Path: /wp-includes/js/dist/notices.js
HTTPS: false
Status: 200
Size: 9783 bytes
Duration: 26ms
request #10 packet (preview):
GET /wp-includes/js/dist/notices.js HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4081279361.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:20:11 GMT
Server: Apache/2.4.67 (Debian)
Last-Modified: Mon, 30 Nov 2026 18:59:17 GMT
ETag: "2637-6618301ad505a"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/javascript
Content-Length: 9783

(function() {
"use strict";
var wp;
(wp ||= {}).notices = (() => {
  var __create = Object.create;
  var __defProp = Object.defineProperty;
  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;
  var __getOwnPropNames = Object.getOwnPropertyNames;
  var __getProtoOf = Object.getPrototypeOf;
  var __hasOwnProp = Object.prototype.hasOwnProperty;
  var __commonJS = (cb, mod) => function __require() {
    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;
  };
  var __export = (target, all) => {
    for (var name in all)
      __defProp(target, name, { get: all[name], enumerable: true });
  };
  var __copyProps = (to, from, except, desc) => {
    if (from && typeof from === "object" || typeof from === "function") {
      for (let key of __getOwnPropNames(from))
        if (!__hasOwnProp.call(to, key) && key !== except)
          __defProp(to, key, { get: () => from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });
    }
    return to;
  };
  var __toESM = (mod, isNodeMode, target) => (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(
    // If the importer is in node compatibility mode or this is not an ESM
    // file that has been converted to a CommonJS file using a Babel-
    // compatible transform (i.e. "__esModule" has not been set), then set
    // "default" to the CommonJS "module.exports" for node compatibility.
    isNodeMode || !mod || !mod.__esModule ? __defProp(target, "default", { value: mod, enumerable: true }) : target,
    mod
  ));
  var __toCommonJS = (mod) => __copyProps(__defProp({}, "__esModule", { value: true }), mod);

  // package-external:@wordpress/data
  var require_data = __commonJS({
    "package-external:@wordpress/data"(exports, module) {
      module.exports = window.wp.data;
    }
  });

  // package-external:@wordpress/components
  var require_components = __commonJS({
    "package-external:@wordpress/components"(exports, module) {
      module.exports = window.wp.components;
    }
  });

  // vendor-external:react/jsx-runtime
  var require_jsx_runtime = __commonJS({
    "vendor-external:react/jsx-runtime"(exports, module) {
      module.exports = window.ReactJSXRuntime;
    }
  });

  // packages/notices/build-module/index.mjs
  var index_exports = {};
  __export(index_exports, {
    InlineNotices: () => InlineNotices,
    SnackbarNotices: () => SnackbarNotices,
    store: () => store
  });

  // packages/notices/build-module/store/index.mjs
  var import_data2 = __toESM(require_data(), 1);

  // packages/notices/build-module/store/reducer.mjs
  var import_data = __toESM(require_data(), 1);
  var notices = (0, import_data.keyedReducer)("context")((state = [], action) => {
    switch (action.type) {
      case "CREATE_NOTICE":
        return [
          ...state.filter(({ id }) => id !== action.notice.id),
          action.notice
        ];
      case "REMOVE_NOTICE":
        return state.filter(({ id }) => id !== action.id);
      case "REMOVE_NOTICES":
        return state.filter(({ id }) => !action.ids.includes(id));
      case "REMOVE_ALL_NOTICES":
        return state.filter(({ type }) => type !== action.noticeType);
      default:
        return state;
    }
  });
  var reducer_default = notices;

  // packages/notices/build-module/store/actions.mjs
  var actions_exports = {};
  __export(actions_exports, {
    createErrorNotice: () => createErrorNotice,
    createInfoNotice: () => createInfoNotice,
    createNotice: () => createNotice,
    createSuccessNotice: () => createSuccessNotice,
    createWarningNotice: () => createWarningNotice,
    removeAllNotices: () => removeAllNotices,
    removeNotice: () => removeNotice,
    removeNotices: () => removeNotices
  });

  // packages/notices/build-module/store/constants.mjs
  var DEFA

--- Request #11 ---
URL: http://127.0.0.1:32828/wp-includes/js/dist/plugins.js
Path: /wp-includes/js/dist/plugins.js
HTTPS: false
Status: 200
Size: 21220 bytes
Duration: 107ms
request #11 packet (preview):
GET /wp-includes/js/dist/plugins.js HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-547309796.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:20:11 GMT
Server: Apache/2.4.67 (Debian)
Last-Modified: Mon, 30 Nov 2026 18:59:17 GMT
ETag: "52e4-6618301ad311a"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/javascript
Content-Length: 21220

(function() {
"use strict";
var wp;
(wp ||= {}).plugins = (() => {
  var __create = Object.create;
  var __defProp = Object.defineProperty;
  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;
  var __getOwnPropNames = Object.getOwnPropertyNames;
  var __getProtoOf = Object.getPrototypeOf;
  var __hasOwnProp = Object.prototype.hasOwnProperty;
  var __commonJS = (cb, mod) => function __require() {
    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;
  };
  var __export = (target, all) => {
    for (var name in all)
      __defProp(target, name, { get: all[name], enumerable: true });
  };
  var __copyProps = (to, from, except, desc) => {
    if (from && typeof from === "object" || typeof from === "function") {
      for (let key of __getOwnPropNames(from))
        if (!__hasOwnProp.call(to, key) && key !== except)
          __defProp(to, key, { get: () => from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });
    }
    return to;
  };
  var __toESM = (mod, isNodeMode, target) => (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(
    // If the importer is in node compatibility mode or this is not an ESM
    // file that has been converted to a CommonJS file using a Babel-
    // compatible transform (i.e. "__esModule" has not been set), then set
    // "default" to the CommonJS "module.exports" for node compatibility.
    isNodeMode || !mod || !mod.__esModule ? __defProp(target, "default", { value: mod, enumerable: true }) : target,
    mod
  ));
  var __toCommonJS = (mod) => __copyProps(__defProp({}, "__esModule", { value: true }), mod);

  // package-external:@wordpress/element
  var require_element = __commonJS({
    "package-external:@wordpress/element"(exports, module) {
      module.exports = window.wp.element;
    }
  });

  // package-external:@wordpress/hooks
  var require_hooks = __commonJS({
    "package-external:@wordpress/hooks"(exports, module) {
      module.exports = window.wp.hooks;
    }
  });

  // package-external:@wordpress/is-shallow-equal
  var require_is_shallow_equal = __commonJS({
    "package-external:@wordpress/is-shallow-equal"(exports, module) {
      module.exports = window.wp.isShallowEqual;
    }
  });

  // package-external:@wordpress/compose
  var require_compose = __commonJS({
    "package-external:@wordpress/compose"(exports, module) {
      module.exports = window.wp.compose;
    }
  });

  // package-external:@wordpress/deprecated
  var require_deprecated = __commonJS({
    "package-external:@wordpress/deprecated"(exports, module) {
      module.exports = window.wp.deprecated;
    }
  });

  // vendor-external:react/jsx-runtime
  var require_jsx_runtime = __commonJS({
    "vendor-external:react/jsx-runtime"(exports, module) {
      module.exports = window.ReactJSXRuntime;
    }
  });

  // packages/plugins/node_modules/react-is/cjs/react-is.development.js
  var require_react_is_development = __commonJS({
    "packages/plugins/node_modules/react-is/cjs/react-is.development.js"(exports) {
      "use strict";
      if (true) {
        (function() {
          "use strict";
          var REACT_ELEMENT_TYPE = /* @__PURE__ */ Symbol.for("react.element");
          var REACT_PORTAL_TYPE = /* @__PURE__ */ Symbol.for("react.portal");
          var REACT_FRAGMENT_TYPE = /* @__PURE__ */ Symbol.for("react.fragment");
          var REACT_STRICT_MODE_TYPE = /* @__PURE__ */ Symbol.for("react.strict_mode");
          var REACT_PROFILER_TYPE = /* @__PURE__ */ Symbol.for("react.profiler");
          var REACT_PROVIDER_TYPE = /* @__PURE__ */ Symbol.for("react.provider");
          var REACT_CONTEXT_TYPE = /* @__PURE__ */ Symbol.for("react.context");
          var REACT_SERVER_CONTEXT_TYPE = /* @__PURE__ */ Symbol.for("react.server_context");
    

--- Request #12 ---
URL: http://127.0.0.1:32828/wp-includes/js/dist/rich-text.js
Path: /wp-includes/js/dist/rich-text.js
HTTPS: false
Status: 200
Size: 107405 bytes
Duration: 233ms
request #12 packet (preview):
GET /wp-includes/js/dist/rich-text.js HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-38465566.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:20:11 GMT
Server: Apache/2.4.67 (Debian)
Last-Modified: Mon, 30 Nov 2026 18:59:17 GMT
ETag: "1a38d-6618301addcfa"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/javascript
Content-Length: 107405

(function() {
"use strict";
var wp;
(wp ||= {}).richText = (() => {
  var __create = Object.create;
  var __defProp = Object.defineProperty;
  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;
  var __getOwnPropNames = Object.getOwnPropertyNames;
  var __getProtoOf = Object.getPrototypeOf;
  var __hasOwnProp = Object.prototype.hasOwnProperty;
  var __commonJS = (cb, mod) => function __require() {
    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;
  };
  var __export = (target, all) => {
    for (var name in all)
      __defProp(target, name, { get: all[name], enumerable: true });
  };
  var __copyProps = (to, from, except, desc) => {
    if (from && typeof from === "object" || typeof from === "function") {
      for (let key of __getOwnPropNames(from))
        if (!__hasOwnProp.call(to, key) && key !== except)
          __defProp(to, key, { get: () => from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });
    }
    return to;
  };
  var __toESM = (mod, isNodeMode, target) => (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(
    // If the importer is in node compatibility mode or this is not an ESM
    // file that has been converted to a CommonJS file using a Babel-
    // compatible transform (i.e. "__esModule" has not been set), then set
    // "default" to the CommonJS "module.exports" for node compatibility.
    isNodeMode || !mod || !mod.__esModule ? __defProp(target, "default", { value: mod, enumerable: true }) : target,
    mod
  ));
  var __toCommonJS = (mod) => __copyProps(__defProp({}, "__esModule", { value: true }), mod);

  // package-external:@wordpress/data
  var require_data = __commonJS({
    "package-external:@wordpress/data"(exports, module) {
      module.exports = window.wp.data;
    }
  });

  // package-external:@wordpress/escape-html
  var require_escape_html = __commonJS({
    "package-external:@wordpress/escape-html"(exports, module) {
      module.exports = window.wp.escapeHtml;
    }
  });

  // package-external:@wordpress/a11y
  var require_a11y = __commonJS({
    "package-external:@wordpress/a11y"(exports, module) {
      module.exports = window.wp.a11y;
    }
  });

  // package-external:@wordpress/i18n
  var require_i18n = __commonJS({
    "package-external:@wordpress/i18n"(exports, module) {
      module.exports = window.wp.i18n;
    }
  });

  // package-external:@wordpress/private-apis
  var require_private_apis = __commonJS({
    "package-external:@wordpress/private-apis"(exports, module) {
      module.exports = window.wp.privateApis;
    }
  });

  // package-external:@wordpress/element
  var require_element = __commonJS({
    "package-external:@wordpress/element"(exports, module) {
      module.exports = window.wp.element;
    }
  });

  // package-external:@wordpress/compose
  var require_compose = __commonJS({
    "package-external:@wordpress/compose"(exports, module) {
      module.exports = window.wp.compose;
  
[info] ... (output truncated at 50000 bytes, see full results in saved file)
[info] multi-packet summary: requests=56, sent=56, responses=56, filtered=0, errors=0, status=map[200:45 404:11]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/77_do_http_request_wp_fine_fp_jsdist_retry/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/77_do_http_request_wp_fine_fp_jsdist_retry/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/77_do_http_request_wp_fine_fp_jsdist_retry/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/77_do_http_request_wp_fine_fp_jsdist_retry/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/77_do_http_request_wp_fine_fp_jsdist_retry/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/77_do_http_request_wp_fine_fp_jsdist_retry/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/77_do_http_request_wp_fine_fp_jsdist_retry/manifest.json)
