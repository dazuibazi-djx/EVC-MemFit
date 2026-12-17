# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq7hniWOPpmF5gI3UsmvOJIWgl
- **Identifier**: wp_version_fine_fp

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 16
method: GET
packet: "GET {{list::row(/wp-includes/js/dist/entities.js|/wp-includes/js/dist/reusable-blocks.js|/wp-includes/js/dist/server-side-render.js|/wp-includes/js/dist/core-data.js|/wp-includes/sodium_compat/|/wp-includes/IXR/|/wp-includes/php-compat/|/wp-includes/style-engine/|/wp-includes/html-api/|/wp-includes/js/dist/commands.js|/wp-includes/interactivity-api/|/wp-includes/class-wp-theme.php|/wp-includes/compat.php|/wp-includes/js/zxcvbn-async.js|/wp-includes/js/media-audiovideo.js|/wp-includes/class-phpass.php)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n"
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
      "body_size": 314,
      "duration_ms": 87,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-includes/js/dist/entities.js",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-includes/js/dist/entities.js HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 97,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:19:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3706539125.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:19:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nContent-Type: text/html; charset=iso-8859-1\r\nContent-Length: 314\r\n\r\n\u003c!DOCTYPE HTML PUBLIC \"-//W3C//DTD HTML 4.01//EN\" \"http://www.w3.org/TR/html4/strict.dtd\"\u003e\n\u003chtml\u003e\u003chead\u003e\n\u003ctitle\u003e404 Not Found\u003c/title\u003e\n\u003c/head\u003e\u003cbody\u003e\n\u003ch1\u003eNot Found\u003c/h1\u003e\n\u003cp\u003eThe requested URL was not found on this server.\u003c/p\u003e\n\u003chr\u003e\n\u003caddress\u003eApache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828\u003c/address\u003e\n\u003c/body\u003e\u003c/html\u003e\n",
      "response_received": true,
      "response_size": 475,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-includes/js/dist/entities.js"
    },
    {
      "artifact_error": null,
      "body_size": 22391,
      "duration_ms": 105,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-includes/js/dist/reusable-blocks.js",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-includes/js/dist/reusable-blocks.js HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 104,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:19:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLast-Modified: Mon, 30 Nov 2026 18:59:17 GMT\r\nETag: \"5777-6618301ad505a\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nContent-Type: text/javascript\r\nContent-Length: 22391\r\n\r\n(function() {\nvar wp;\n(wp ||= {}).reusableBlocks = (() =\u003e {\n  var __create = Object.create;\n  var __defProp = Object.defineProperty;\n  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;\n  var __getOwnPropNames = Object.getOwnPropertyNames;\n  var __getProtoOf = Object.getPrototypeOf;\n  var __hasOwnProp = Object.prototype.hasOwnProperty;\n  var __commonJS = (cb, mod) =\u003e function __require() {\n    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;\n  };\n  var __export = (target, all) =\u003e {\n    for (var name in all)\n      __defProp(target, name, { get: all[name], enumerable: true });\n  };\n  var __copyProps = (to, from, except, desc) =\u003e {\n    if (from \u0026\u0026 typeof from === \"object\" || typeof from === \"function\") {\n      for (let key of __getOwnPropNames(from))\n        if (!__hasOwnProp.call(to, key) \u0026\u0026 key !== except)\n          __defProp(to, key, { get: () =\u003e from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });\n    }\n    return to;\n  };\n  var __toESM = (mod, isNodeMode, target) =\u003e (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(\n    // If the importer is in node compatibility mode or this is not an ESM\n    // file that has been converted to a CommonJS file using a Babel-\n    // compatible transform (i.e. \"__esModule\" has not been set), then set\n    // \"default\" to the CommonJS \"module.exports\" for node compatibility.\n    isNodeMode || !mod || !mod.__esModule ? __defProp(target, \"default\", { value: mod, enumerable: true }) : target,\n    mod\n  ));\n  var __toCommonJS = (mod) =\u003e __copyProps(__defProp({}, \"__esModule\", { value: true }), mod);\n\n  // package-external:@wordpress/data\n  var require_data = __commonJS({\n    \"package-external:@wordpress/data\"(exports, module) {\n      module.exports = window.wp.data;\n    }\n  });\n\n  // package-external:@wordpress/block-editor\n  var require_block_editor = __commonJS({\n    \"package-external:@wordpress/block-editor\"(exports, module) {\n      module.exports = window.wp.blockEditor;\n    }\n  });\n\n  // package-external:@wordpress/blocks\n  var require_blocks = __commonJS({\n    \"package-external:@wordpress/blocks\"(exports, module) {\n      module.exports = window.wp.blocks;\n    }\n  });\n\n  // package-external:@wordpress/i18n\n  var require_i18n = __commonJS({\n    \"package-external:@wordpress/i18n\"(exports, module) {\n      module.exports = window.wp.i18n;\n    }\n  });\n\n  // package-external:@wordpress/deprecated\n  var require_deprecated = __commonJS({\n    \"package-external:@wordpress/deprecated\"(exports, module) {\n      module.exports = window.wp.deprecated;\n    }\n  });\n\n  // package-external:@wordpress/element\n  var require_element = __commonJS({\n    \"package-external:@wordpress/element\"(exports, module) {\n      module.exports = window.wp.element;\n    }\n  });\n\n  // package-external:@wordpress/components\n  var require_components = __commonJS({\n    \"package-external:@wordpress/components\"(exports, module) {\n      module.exports = window.wp.components;\n    }\n  });\n\n  // package-external:@wordpress/primitives\n  var require_primitives = __commonJS({\n    \"package-external:@wordpress/primitives\"(exports, module) {\n      module.exports = window.wp.primitives;\n    }\n  });\n\n  // vendor-external:react/jsx-runtime\n  var require_jsx_runtime = __commonJS({\n    \"vendor-external:react/jsx-runtime\"(exports, module) {\n      module.exports = window.ReactJSXRuntime;\n    }\n  });\n\n  // package-external:@wordpress/notices\n  var require_notices = __commonJS({\n    \"package-external:@wordpress/notices\"(exports, module) {\n      module.exports = window.wp.notices;\n    }\n  });\n\n  // package-external:@wordpress/core-data\n  var require_core_data = __commonJS({\n    \"package-external:@wordpress/core-data\"(exports, module) {\n      module.exports = window.wp.coreData;\n    }\n  });\n\n  // package-external:@wordpress/url\n  var require_url = __commonJS({\n    \"package-external:@wordpress/url\"(exports, module) {\n      module.exports = window.wp.url;\n    }\n  });\n\n  // packages/reusable-blocks/build-module/index.mjs\n  var index_exports = {};\n  __export(index_exports, {\n    ReusableBlocksMenuItems: () =\u003e ReusableBlocksMenuItems,\n    store: () =\u003e store\n  });\n\n  // packages/reusable-blocks/build-module/store/index.mjs\n  var import_data2 = __toESM(require_data(), 1);\n\n  // packages/reusable-blocks/build-module/store/actions.mjs\n  var actions_exports = {};\n  __export(actions_exports, {\n    __experimentalConvertBlockToStatic: () =\u003e __experimentalConvertBlockToStatic,\n    __experimentalConvertBlocksToReusable: () =\u003e __experimentalConvertBlocksToReusable,\n    __experimentalDeleteReusableBlock: () =\u003e __experimentalDeleteReusableBlock,\n    __experimentalSetEditingReusableBlock: () =\u003e __experimentalSetEditingReusableBlock\n  });\n  var import_block_editor = __toESM(require_block_editor(), 1);\n  var import_bl",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1881441378.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:19:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLast-Modified: Mon, 30 Nov 2026 18:59:17 GMT\r\nETag: \"5777-6618301ad505a\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nContent-Type: text/javascript\r\nContent-Length: 22391\r\n\r\n(function() {\nvar wp;\n(wp ||= {}).reusableBlocks = (() =\u003e {\n  var __create = Object.create;\n  var __defProp = Object.defineProperty;\n  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;\n  var __getOwnPropNames = Object.getOwnPropertyNames;\n  var __getProtoOf = Object.getPrototypeOf;\n  var __hasOwnProp = Object.prototype.hasOwnProperty;\n  var __commonJS = (cb, mod) =\u003e function __require() {\n    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;\n  };\n  var __export = (target, all) =\u003e {\n    for (var name in all)\n      __defProp(target, name, { get: all[name], enumerable: true });\n  };\n  var __copyProps = (to, from, except, desc) =\u003e {\n    if (from \u0026\u0026 typeof from === \"object\" || typeof from === \"function\") {\n      for (let key of __getOwnPropNames(from))\n        if (!__hasOwnProp.call(to, key) \u0026\u0026 key !== except)\n          __defProp(to, key, { get: () =\u003e from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });\n    }\n    return to;\n  };\n  var __toESM = (mod, isNodeMode, target) =\u003e (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(\n    // If the importer is in node compatibility mode or this is not an ESM\n    // file that has been converted to a CommonJS file using a Babel-\n    // compatible transform (i.e. \"__esModule\" has not been set), then set\n    // \"default\" to the CommonJS \"module.exports\" for node compatibility.\n    isNodeMode || !mod || !mod.__esModule ? __defProp(target, \"default\", { value: mod, enumerable: true }) : target,\n    mod\n  ));\n  var __toCommonJS = (mod) =\u003e __copyProps(__defProp({}, \"__esModule\", { value: true }), mod);\n\n  // package-external:@wordpress/data\n  var require_data = __commonJS({\n    \"package-external:@wordpress/data\"(exports, module) {\n      module.exports = window.wp.data;\n    }\n  });\n\n  // package-external:@wordpress/block-editor\n  var require_block_editor = __commonJS({\n    \"package-external:@wordpress/block-editor\"(exports, module) {\n      module.exports = window.wp.blockEditor;\n    }\n  });\n\n  // package-external:@wordpress/blocks\n  var require_blocks = __commonJS({\n    \"package-external:@wordpress/blocks\"(exports, module) {\n      module.exports = window.wp.blocks;\n    }\n  });\n\n  // package-external:@wordpress/i18n\n  var require_i18n = __commonJS({\n    \"package-external:@wordpress/i18n\"(exports, module) {\n      module.exports = window.wp.i18n;\n    }\n  });\n\n  // package-external:@wordpress/deprecated\n  var require_deprecated = __commonJS({\n    \"package-external:@wordpress/deprecated\"(exports, module) {\n      module.exports = window.wp.deprecated;\n    }\n  });\n\n  // package-external:@wordpress/element\n  var require_element = __commonJS({\n    \"package-external:@wordpress/element\"(exports, module) {\n      module.exports = window.wp.element;\n    }\n  });\n\n  // package-external:@wordpress/components\n  var require_components = __commonJS({\n    \"package-external:@wordpress/components\"(exports, module) {\n      module.exports = window.wp.components;\n    }\n  });\n\n  // package-external:@wordpress/primitives\n  var require_primitives = __commonJS({\n    \"package-external:@wordpress/primitives\"(exports, module) {\n      module.exports = window.wp.primitives;\n    }\n  });\n\n  // vendor-external:react/jsx-runtime\n  var require_jsx_runtime = __commonJS({\n    \"vendor-external:react/jsx-runtime\"(exports, module) {\n      module.exports = window.ReactJSXRuntime;\n    }\n  });\n\n  // package-external:@wordpress/notices\n  var require_notices = __commonJS({\n    \"package-external:@wordpress/notices\"(exports, module) {\n      module.exports = window.wp.notices;\n    }\n  });\n\n  // package-external:@wordpress/core-data\n  var require_core_data = __commonJS({\n    \"package-external:@wordpress/core-data\"(exports, module) {\n      module.exports = window.wp.coreData;\n    }\n  });\n\n ",
      "response_received": true,
      "response_size": 22652,
      "response_truncated": true,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-includes/js/dist/reusable-blocks.js"
    },
    {
      "artifact_error": null,
      "body_size": 11588,
      "duration_ms": 8,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-includes/js/dist/server-side-render.js",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-includes/js/dist/server-side-render.js HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 107,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:19:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLast-Modified: Mon, 30 Nov 2026 18:59:17 GMT\r\nETag: \"2d44-6618301adcd5a\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nContent-Type: text/javascript\r\nContent-Length: 11588\r\n\r\n(function() {\n\"use strict\";\nvar wp;\n(wp ||= {}).serverSideRender = (() =\u003e {\n  var __create = Object.create;\n  var __defProp = Object.defineProperty;\n  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;\n  var __getOwnPropNames = Object.getOwnPropertyNames;\n  var __getProtoOf = Object.getPrototypeOf;\n  var __hasOwnProp = Object.prototype.hasOwnProperty;\n  var __commonJS = (cb, mod) =\u003e function __require() {\n    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;\n  };\n  var __export = (target, all) =\u003e {\n    for (var name in all)\n      __defProp(target, name, { get: all[name], enumerable: true });\n  };\n  var __copyProps = (to, from, except, desc) =\u003e {\n    if (from \u0026\u0026 typeof from === \"object\" || typeof from === \"function\") {\n      for (let key of __getOwnPropNames(from))\n        if (!__hasOwnProp.call(to, key) \u0026\u0026 key !== except)\n          __defProp(to, key, { get: () =\u003e from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });\n    }\n    return to;\n  };\n  var __toESM = (mod, isNodeMode, target) =\u003e (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(\n    // If the importer is in node compatibility mode or this is not an ESM\n    // file that has been converted to a CommonJS file using a Babel-\n    // compatible transform (i.e. \"__esModule\" has not been set), then set\n    // \"default\" to the CommonJS \"module.exports\" for node compatibility.\n    isNodeMode || !mod || !mod.__esModule ? __defProp(target, \"default\", { value: mod, enumerable: true }) : target,\n    mod\n  ));\n  var __toCommonJS = (mod) =\u003e __copyProps(__defProp({}, \"__esModule\", { value: true }), mod);\n\n  // package-external:@wordpress/element\n  var require_element = __commonJS({\n    \"package-external:@wordpress/element\"(exports, module) {\n      module.exports = window.wp.element;\n    }\n  });\n\n  // package-external:@wordpress/i18n\n  var require_i18n = __commonJS({\n    \"package-external:@wordpress/i18n\"(exports, module) {\n      module.exports = window.wp.i18n;\n    }\n  });\n\n  // package-external:@wordpress/components\n  var require_components = __commonJS({\n    \"package-external:@wordpress/components\"(exports, module) {\n      module.exports = window.wp.components;\n    }\n  });\n\n  // package-external:@wordpress/data\n  var require_data = __commonJS({\n    \"package-external:@wordpress/data\"(exports, module) {\n      module.exports = window.wp.data;\n    }\n  });\n\n  // package-external:@wordpress/compose\n  var require_compose = __commonJS({\n    \"package-external:@wordpress/compose\"(exports, module) {\n      module.exports = window.wp.compose;\n    }\n  });\n\n  // package-external:@wordpress/api-fetch\n  var require_api_fetch = __commonJS({\n    \"package-external:@wordpress/api-fetch\"(exports, module) {\n      module.exports = window.wp.apiFetch;\n    }\n  });\n\n  // package-external:@wordpress/url\n  var require_url = __commonJS({\n    \"package-external:@wordpress/url\"(exports, module) {\n      module.exports = window.wp.url;\n    }\n  });\n\n  // package-external:@wordpress/blocks\n  var require_blocks = __commonJS({\n    \"package-external:@wordpress/blocks\"(exports, module) {\n      module.exports = window.wp.blocks;\n    }\n  });\n\n  // vendor-external:react/jsx-runtime\n  var require_jsx_runtime = __commonJS({\n    \"vendor-external:react/jsx-runtime\"(exports, module) {\n      module.exports = window.ReactJSXRuntime;\n    }\n  });\n\n  // packages/server-side-render/build-module/index.mjs\n  var index_exports = {};\n  __export(index_exports, {\n    ServerSideRender: () =\u003e ServerSideRenderWithPostId,\n    default: () =\u003e index_default,\n    useServerSideRender: () =\u003e useServerSideRender\n  });\n\n  // packages/server-side-render/build-module/server-side-render.mjs\n  var import_element2 = __toESM(require_element(), 1);\n  var import_i18n = __toESM(require_i18n(), 1);\n  var import_components = __toESM(require_components(), 1);\n  var import_data = __toESM(require_data(), 1);\n\n  // packages/server-side-render/build-module/hook.mjs\n  var import_compose = __toESM(require_compose(), 1);\n  var import_element = __toESM(require_element(), 1);\n  var import_api_fetch = __toESM(require_api_fetch(), 1);\n  var import_url = __toESM(require_url(), 1);\n  var import_blocks = __toESM(require_blocks(), 1);\n  function rendererPath(block, attributes = null, urlQueryArgs = {}) {\n    return (0, import_url.addQueryArgs)(`/wp/v2/block-renderer/${block}`, {\n      context: \"edit\",\n      ...null !== attributes ? { attributes } : {},\n      ...urlQueryArgs\n    });\n  }\n  function removeBlockSupportAttributes(attributes) {\n    const {\n      backgroundColor,\n      borderColor,\n      fontFamily,\n      fontSize,\n      gradient,\n      textColor,\n      className,\n      ...restAttributes\n    } = attributes;\n    const {\n      border,\n      color,\n      elements,\n      shadow,\n      spacing,\n      typography,\n    ",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1497859927.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:19:28 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nLast-Modified: Mon, 30 Nov 2026 18:59:17 GMT\r\nETag: \"2d44-6618301adcd5a\"\r\nAccept-Ranges: bytes\r\nVary: Accept-Encoding\r\nContent-Type: text/javascript\r\nContent-Length: 11588\r\n\r\n(function() {\n\"use strict\";\nvar wp;\n(wp ||= {}).serverSideRender = (() =\u003e {\n  var __create = Object.create;\n  var __defProp = Object.defineProperty;\n  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;\n  var __getOwnPropNames = Object.getOwnPropertyNames;\n  var __getProtoOf = Object.getPrototypeOf;\n  var __hasOwnProp = Object.prototype.hasOwnProperty;\n  var __commonJS = (cb, mod) =\u003e function __require() {\n    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;\n  };\n  var __export = (target, all) =\u003e {\n    for (var name in all)\n      __defProp(target, name, { get: all[name], enumerable: true });\n  };\n  var __copyProps = (to, from, except, desc) =\u003e {\n    if (from \u0026\u0026 typeof from === \"object\" || typeof from === \"function\") {\n      for (let key of __getOwnPropNames(from))\n        if (!__hasOwnProp.call(to, key) \u0026\u0026 key !== except)\n          __defProp(to, key, { get: () =\u003e from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });\n    }\n    return to;\n  };\n  var __toESM = (mod, isNodeMode, target) =\u003e (target = mod != null ? __create(__getProtoOf(mod)) : {}, __copyProps(\n    // If the importer is in node compatibility mode or this is not an ESM\n    // file that has been converted to a CommonJS file using a Babel-\n    // compatible transform (i.e. \"__esModule\" has not been set), then set\n    // \"default\" to the CommonJS \"module.exports\" for node compatibility.\n    isNodeMode || !mod || !mod.__esModule ? __defProp(target, \"default\", { value: mod, enumerable: true }) : target,\n    mod\n  ));\n  var __toCommonJS = (mod) =\u003e __copyProps(__defProp({}, \"__esModule\", { value: true }), mod);\n\n  // package-external:@wordpress/element\n  var require_element = __commonJS({\n    \"package-external:@wordpress/element\"(exports, module) {\n      module.exports = window.wp.element;\n    }\n  });\n\n  // package-external:@wordpress/i18n\n  var require_i18n = __commonJS({\n    \"package-external:@wordpress/i18n\"(exports, module) {\n      module.exports = window.wp.i18n;\n    }\n  });\n\n  // package-external:@wordpress/components\n  var require_components = __commonJS({\n    \"package-external:@wordpress/components\"(exports, module) {\n      module.exports = window.wp.components;\n    }\n  });\n\n  // package-external:@wordpress/data\n  var require_data = __commonJS({\n    \"package-external:@wordpress/data\"(exports, module) {\n      module.exports = window.wp.data;\n    }\n  });\n\n  // package-external:@wordpress/compose\n  var require_compose = __commonJS({\n    \"package-external:@wordpress/compose\"(exports, module) {\n      module.exports = window.wp.compose;\n    }\n  });\n\n  // package-external:@wordpress/api-fetch\n  var require_api_fetch = __commonJS({\n    \"package-external:@wordpress/api-fetch\"(exports, module) {\n      module.exports = window.wp.apiFetch;\n    }\n  });\n\n  // package-external:@wordpress/url\n  var require_url = __commonJS({\n    \"package-external:@wordpress/url\"(exports, module) {\n      module.exports = window.wp.url;\n    }\n  });\n\n  // package-external:@wordpress/blocks\n  var require_blocks = __commonJS({\n    \"package-external:@wordpress/blocks\"(exports, module) {\n      module.exports = window.wp.blocks;\n    }\n  });\n\n  // vendor-external:react/jsx-runtime\n  var require_jsx_runtime = __commonJS({\n    \"vendor-external:react/jsx-runtime\"(exports, module) {\n      module.exports = window.ReactJSXRuntime;\n    }\n  });\n\n  // packages/server-side-render/build-module/index.mjs\n  var index_exports = {};\n  __export(index_exports, {\n    ServerSideRender: () =\u003e ServerSideRenderWithPostId,\n    default: () =\u003e index_default,\n    useServerSideRender: () =\u003e useServerSideRender\n  });\n\n  // packages/server-side-render/build-module/server-side-render.mjs\n  var import_element2 = __toESM(require_element(), 1);\n  var import_i18n = __toESM(require_i18n(), 1);\n  ",
      "response_received": true,
      "response_size": 11849,
      "response_truncated": true,
      "status_code": 200,
     

... [truncated 23662 tokens, 116521 bytes and 1700 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

n(), 1);
  

--- Request #4 ---
URL: http://127.0.0.1:32828/wp-includes/js/dist/core-data.js
Path: /wp-includes/js/dist/core-data.js
HTTPS: false
Status: 200
Size: 677177 bytes
Duration: 86ms
request #4 packet (preview):
GET /wp-includes/js/dist/core-data.js HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2322221268.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:19:28 GMT
Server: Apache/2.4.67 (Debian)
Last-Modified: Mon, 30 Nov 2026 18:59:17 GMT
ETag: "a5539-6618301adcd5a"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/javascript
Content-Length: 677177

(function() {
"use strict";
var wp;
(wp ||= {}).coreData = (() => {
  var __create = Object.create;
  var __defProp = Object.defineProperty;
  var __getOwnPropDesc = Object.getOwnPropertyDescriptor;
  var __getOwnPropNames = Object.getOwnPropertyNames;
  var __getProtoOf = Object.getPrototypeOf;
  var __hasOwnProp = Object.prototype.hasOwnProperty;
  var __commonJS = (cb, mod) => function __require() {
    return mod || (0, cb[__getOwnPropNames(cb)[0]])((mod = { exports: {} }).exports, mod), mod.exports;
  };
  var __export = (target, all2) => {
    for (var name in all2)
      __defProp(target, name, { get: all2[name], enumerable: true });
  };
  var __copyProps = (to, from2, except, desc) => {
    if (from2 && typeof from2 === "object" || typeof from2 === "function") {
      for (let key of __getOwnPropNames(from2))
        if (!__hasOwnProp.call(to, key) && key !== except)
          __defProp(to, key, { get: () => from2[key], enumerable: !(desc = __getOwnPropDesc(from2, key)) || desc.enumerable });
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

  // node_modules/fast-deep-equal/es6/index.js
  var require_es6 = __commonJS({
    "node_modules/fast-deep-equal/es6/index.js"(exports, module) {
      "use strict";
      module.exports = function equal(a, b) {
        if (a === b) return true;
        if (a && b && typeof a == "object" && typeof b == "object") {
          if (a.constructor !== b.constructor) return false;
          var length2, i, keys2;
          if (Array.isArray(a)) {
            length2 = a.length;
            if (length2 != b.length) return false;
            for (i = length2; i-- !== 0; )
              if (!equal(a[i], b[i])) return false;
            return true;
          }
          if (a instanceof Map && b instanceof Map) {
            if (a.size !== b.size) return false;
            for (i of a.entries())
              if (!b.has(i[0])) return false;
            for (i of a.entries())
              if (!equal(i[1], b.get(i[0]))) return false;
            return true;
          }
          if (a instanceof Set && b instanceof Set) {
            if (a.size !== b.size) return false;
            for (i of a.entries())
              if (!b.has(i[0])) return false;
            return true;
          }
          if (ArrayBuffer.isView(a) && ArrayBuffer.isView(b)) {
            length2 = a.length;
            if (length2 != b.length) return false;
            for (i = length2; i-- !== 0; )
              if (a[i] !== b[i]) return false;
            return true;
          }
          if (a.constructor === RegExp) return a.source === b.source && a.flags === b.flags;
          if (a.valueOf !== Object.prototype.valueOf) return a.valueOf() === b.valueOf();
          if (a.toString !== Object.prototype.toString) return a.toString() === b.toString();
          keys2 = Object.keys(a);
          length2 = keys2.length;
          if (length2 !== Object.keys(b).length) return false;
          for (i = length2; i-- !== 0; )
            if (!Object.prototype.hasOwnProperty.call

--- Request #5 ---
URL: http://127.0.0.1:32828/wp-includes/sodium_compat/
Path: /wp-includes/sodium_compat/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 4ms
request #5 packet (preview):
GET /wp-includes/sodium_compat/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1456685092.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:19:28 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #6 ---
URL: http://127.0.0.1:32828/wp-includes/IXR/
Path: /wp-includes/IXR/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 105ms
request #6 packet (preview):
GET /wp-includes/IXR/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2097122320.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:19:28 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #7 ---
URL: http://127.0.0.1:32828/wp-includes/php-compat/
Path: /wp-includes/php-compat/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 101ms
request #7 packet (preview):
GET /wp-includes/php-compat/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1749918636.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:19:28 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #8 ---
URL: http://127.0.0.1:32828/wp-includes/style-engine/
Path: /wp-includes/style-engine/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 12ms
request #8 packet (preview):
GET /wp-includes/style-engine/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3307967292.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:19:28 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #9 ---
URL: http://127.0.0.1:32828/wp-includes/html-api/
Path: /wp-includes/html-api/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 16ms
request #9 packet (preview):
GET /wp-includes/html-api/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1501230278.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:19:28 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #10 ---
URL: http://127.0.0.1:32828/wp-includes/js/dist/commands.js
Path: /wp-includes/js/dist/commands.js
HTTPS: false
Status: 200
Size: 131739 bytes
Duration: 17ms
request #10 packet (preview):
GET /wp-includes/js/dist/commands.js HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4190586301.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:19:28 GMT
Server: Apache/2.4.67 (Debian)
Last-Modified: Mon, 30 Nov 2026 18:59:16 GMT
ETag: "2029b-6618301acc3ba"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/javascript
Content-Length: 131739

(function() {
var wp;
(wp ||= {}).commands = (() => {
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

  // vendor-external:react
  var require_react = __commonJS({
    "vendor-external:react"(exports, module) {
      module.exports = window.React;
    }
  });

  // vendor-external:react/jsx-runtime
  var require_jsx_runtime = __commonJS({
    "vendor-external:react/jsx-runtime"(exports, module) {
      module.exports = window.ReactJSXRuntime;
    }
  });

  // vendor-external:react-dom
  var require_react_dom = __commonJS({
    "vendor-external:react-dom"(exports, module) {
      module.exports = window.ReactDOM;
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

  // package-external:@wordpress/i18n
  var require_i18n = __commonJS({
    "package-external:@wordpress/i18n"(exports, module) {
      module.exports = window.wp.i18n;
    }
  });

  // package-external:@wordpress/components
  var require_components = __commonJS({
    "package-external:@wordpress/components"(exports, module) {
      module.exports = window.wp.components;
    }
  });

  // package-external:@wordpress/keyboard-shortcuts
  var require_keyboard_shortcuts = __commonJS({
    "package-external:@wordpress/keyboard-shortcuts"(exports, module) {
      module.exports = window.wp.keyboardShortcuts;
    }
  });

  // package-external:@wordpress/primitives
  var require_primitives = __commonJS({
    "package-external:@wordpress/primitives"(exports, module) {
      module.exports = window.wp.primitives;
    }
  });

  // package-external:@wordpress/private-apis
  var require_private_apis = __commonJS({
    "package-external:@wordpress/private-apis"(exports, module) {
      module.exports = window.wp.privateApis;
    }
  });

  // package-external:@wordpress/preferences
  var require_preferences = __commonJS({
    "package-external:@wordpress/preferences"(exports, module) {
      module.exports = window.wp.preferences;
    }
  });

  // packages/co

--- Request #11 ---
URL: http://127.0.0.1:32828/wp-includes/interactivity-api/
Path: /wp-includes/interactivity-api/
HTTPS: false
Status: 403
Size: 317 bytes
Duration: 17ms
request #11 packet (preview):
GET /wp-includes/interactivity-api/ HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2994628372.txt
Response:
HTTP/1.1 403 Forbidden
Date: Mon, 30 Nov 2026 19:19:28 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32828</address>
</body></html>


--- Request #12 ---
URL: http://127.0.0.1:32828/wp-includes/class-wp-theme.php
Path: /wp-includes/class-wp-theme.php
HTTPS: false
Status: 200
Size: 0 bytes
Duration: 16ms
request #12 packet (preview):
GET /wp-includes/class-wp-theme.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-899999129.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:19:28 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #13 ---
URL: http://127.0.0.1:32828/wp-includes/compat.php
Path: /wp-includes/compat.php
HTTPS: false
Status: 200
Size: 0 bytes
Duration: 17ms
request #13 packet (preview):
GET /wp-includes/compat.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-72668534.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:19:28 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #14 ---
URL: http://127.0.0.1:32828/wp-includes/js/zxcvbn-async.js
Path: /wp-includes/js/zxcvbn-async.js
HTTPS: false
Status: 200
Size: 821 bytes
Duration: 19ms
request #14 packet (preview):
GET /wp-includes/js/zxcvbn-async.js HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-221002990.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:19:28 GMT
Server: Apache/2.4.67 (Debian)
Last-Modified: Tue, 05 May 2026 09:19:26 GMT
ETag: "335-6510e8b234380"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/javascript
Content-Length: 821

/**
 * @output wp-includes/js/zxcvbn-async.js
 */

/* global _zxcvbnSettings */

/**
 * Loads zxcvbn asynchronously by inserting an async script tag before the first
 * script tag on the page.
 *
 * This makes sure zxcvbn isn't blocking loading the page as it is a big
 * library. The source for zxcvbn is read from the _zxcvbnSettings global.
 */
(function() {
  var async_load = function() {
    var first, s;
    s = document.createElement('script');
    s.src = _zxcvbnSettings.src;
    s.type = 'text/javascript';
    s.async = true;
    first = document.getElementsByTagName('script')[0];
    return first.parentNode.insertBefore(s, first);
  };

  if (window.attachEvent != null) {
    window.attachEvent('onload', async_load);
  } else {
    window.addEventListener('load', async_load, false);
  }
}).call(this);


--- Request #15 ---
URL: http://127.0.0.1:32828/wp-includes/js/media-audiovideo.js
Path: /wp-includes/js/media-audiovideo.js
HTTPS: false
Status: 200
Size: 24717 bytes
Duration: 26ms
request #15 packet (preview):
GET /wp-includes/js/media-audiovideo.js HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3478227301.txt
Response (truncated):
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:19:28 GMT
Server: Apache/2.4.67 (Debian)
Last-Modified: Mon, 30 Nov 2026 18:59:17 GMT
ETag: "608d-6618301ae0bda"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/javascript
Content-Length: 24717

/******/ (() => { // webpackBootstrap
/******/ 	var __webpack_modules__ = ({

/***/ 1206
(module) {

var State = wp.media.controller.State,
	l10n = wp.media.view.l10n,
	AudioDetails;

/**
 * wp.media.controller.AudioDetails
 *
 * The controller for the Audio Details state
 *
 * @memberOf wp.media.controller
 *
 * @class
 * @augments wp.media.controller.State
 * @augments Backbone.Model
 */
AudioDetails = State.extend(/** @lends wp.media.controller.AudioDetails.prototype */{
	defaults: {
		id: 'audio-details',
		toolbar: 'audio-details',
		title: l10n.audioDetailsTitle,
		content: 'audio-details',
		menu: 'audio-details',
		router: false,
		priority: 60
	},

	initialize: function( options ) {
		this.media = options.media;
		State.prototype.initialize.apply( this, arguments );
	}
});

module.exports = AudioDetails;


/***/ },

/***/ 5039
(module) {

/**
 * wp.media.controller.VideoDetails
 *
 * The controller for the Video Details state
 *
 * @memberOf wp.media.controller
 *
 * @class
 * @augments wp.media.controller.State
 * @augments Backbone.Model
 */
var State = wp.media.controller.State,
	l10n = wp.media.view.l10n,
	VideoDetails;

VideoDetails = State.extend(/** @lends wp.media.controller.VideoDetails.prototype */{
	defaults: {
		id: 'video-details',
		toolbar: 'video-details',
		title: l10n.videoDetailsTitle,
		content: 'video-details',
		menu: 'video-details',
		router: false,
		priority: 60
	},

	initialize: function( options ) {
		this.media = options.media;
		State.prototype.initialize.apply( this, arguments );
	}
});

module.exports = VideoDetails;


/***/ },

/***/ 241
(module) {

/**
 * wp.media.model.PostMedia
 *
 * Shared model class for audio and video. Updates the model after
 *   "Add Audio|Video Source" and "Replace Audio|Video" states return
 *
 * @memberOf wp.media.model
 *
 * @class
 * @augments Backbone.Model
 */
var PostMedia = Backbone.Model.extend(/** @lends wp.media.model.PostMedia.prototype */{
	initialize: function() {
		this.attachment = false;
	},

	setSource: function( attachment ) {
		this.attachment = attachment;
		this.extension = attachment.get( 'filename' ).split('.').pop();

		if ( this.get( 'src' ) && this.extension === this.get( 'src' ).split('.').pop() ) {
			this.unset( 'src' );
		}

		if ( _.contains( wp.media.view.settings.embedExts, this.extension ) ) {
			this.set( this.extension, this.attachment.get( 'url' ) );
		} else {
			this.unset( this.extension );
		}
	},

	changeAttachment: function( attachment ) {
		this.setSource( attachment );

		this.unset( 'src' );
		_.each( _.without( wp.media.view.settings.embedExts, this.extension ), function( ext ) {
			this.unset( ext );
		}, this );
	}
});

module.exports = PostMedia;


/***/ },

/***/ 3713
(module) {

var MediaDetails = wp.media.view.MediaDetails,
	AudioDetails;

/**
 * wp.media.view.AudioDetails
 *
 * @memberOf wp.media.view
 *
 * @class
 * @augments wp.media.view.MediaDetails
 * @augments wp.media.view.Settings.AttachmentDisplay
 * @augments wp.media.view.Settings
 * @augments wp.media.View
 * @augments wp.Backbone.View
 * @augments Backbone.View
 */
AudioDetails = MediaDetails.extend(/** @lends wp.media.view.AudioDetails.prototype */{
	className: 'audio-details',
	template:  wp.template('audio-details'),

	setMedia: function() {
		var audio = this.$('.wp-audio-shortcode');

		if ( audio.find( 'source' ).length ) {
			if ( audio.is(':hidden') ) {
				audio.show();
			}
			this.media = MediaDetails.prepareSrc( audio.get(0) );
		} else {
			audio.hide();
			this.media = false;
		}

		return this;
	}
});

module.exports = AudioDetails;


/***/ },

/***/ 175
(module) {

var MediaDetails = wp.media.view.MediaFrame.MediaDetails,
	MediaLibrary = wp.media.controller.MediaLibrary,

	l10n = wp.media.view.l10n,
	AudioDetails;

/**
 * wp.media.view.MediaFrame.AudioDetails
 *
 *

--- Request #16 ---
URL: http://127.0.0.1:32828/wp-includes/class-phpass.php
Path: /wp-includes/class-phpass.php
HTTPS: false
Status: 200
Size: 0 bytes
Duration: 29ms
request #16 packet (preview):
GET /wp-includes/class-phpass.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2760087533.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:19:28 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Content-Type: text/html; charset=UTF-8
Content-Length: 0



=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /wp-includes/js/dist/entities.js | 404 | 314 | 87ms | 
2 | /wp-includes/js/dist/reusable-blocks.js | 200 | 22391 | 105ms | 
3 | /wp-includes/js/dist/server-side-render.js | 200 | 11588 | 8ms | 
4 | /wp-includes/js/dist/core-data.js | 200 | 677177 | 86ms | 
5 | /wp-includes/sodium_compat/ | 403 | 317 | 4ms | 
6 | /wp-includes/IXR/ | 403 | 317 | 105ms | 
7 | /wp-includes/php-compat/ | 403 | 317 | 101ms | 
8 | /wp-includes/style-engine/ | 403 | 317 | 12ms | 
9 | /wp-includes/html-api/ | 403 | 317 | 16ms | 
10 | /wp-includes/js/dist/commands.js | 200 | 131739 | 17ms | 
11 | /wp-includes/interactivity-api/ | 403 | 317 | 17ms | 
12 | /wp-includes/class-wp-theme.php | 200 | 0 | 16ms | 
13 | /wp-includes/compat.php | 200 | 0 | 17ms | 
14 | /wp-includes/js/zxcvbn-async.js | 200 | 821 | 19ms | 
15 | /wp-includes/js/media-audiovideo.js | 200 | 24717 | 26ms | 
16 | /wp-includes/class-phpass.php | 200 | 0 | 29ms | 

[info] multi-packet summary: requests=16, sent=16, responses=16, filtered=0, errors=0, status=map[200:9 403:6 404:1]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/75_do_http_request_wp_version_fine_fp/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/75_do_http_request_wp_version_fine_fp/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/75_do_http_request_wp_version_fine_fp/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/75_do_http_request_wp_version_fine_fp/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/75_do_http_request_wp_version_fine_fp/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/75_do_http_request_wp_version_fine_fp/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/75_do_http_request_wp_version_fine_fp/manifest.json)
