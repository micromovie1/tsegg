# Roadmap

接下来要做的（按优先级）。

## 第一梯队：跑通真正的「多文件 tsc 编译」

### checker 补强（Stage B4：checker-flow-generics）

- **控制流收窄（Control-Flow Narrowing）**：`typeof`、`instanceof`、`in`、`===`/`!==`、真值判断、可辨识联合（discriminated unions），把已经移植好的 binder flow graph 真正用起来
- **泛型实参推断（Generic Type Argument Inference）**：`identity("hi")` 自动推 `T = string`、约束校验（`extends`）
- **常见高级类型运算**：索引访问 `T[K]`、`keyof T`、条件类型 `T extends U ? X : Y`、映射类型 `{ [K in keyof T]: ... }`、内置工具类型（`Partial`/`Pick`/`Record` 等）
- **跨文件导入/导出符号解析**（import/export 类型与值）

### tsoptions（tsconfig.json 与 CLI 参数解析）

- `CompilerOptions`、`tsconfig.json` 读取与 `extends` 继承、命令行 flag 解析

### compiler.Program + execute（Stage C：多文件编译驱动 & tsegg CLI）

- 用 `vfs.MemFS` + `module.new_resolver`（返回 `DefaultResolver`）从入口文件递归加载依赖
- 串联 parser → binder → checker → transformers/printer → 写出 `.js` 文件，并用 `diagnosticwriter` 输出带源码行号和下划线的诊断
- 做出可直接运行的 tsegg CLI（`tsegg file.ts` / `tsegg -p tsconfig.json`）
- **内置 `lib.*.d.ts` 打包（bundled）并加载**：让 `Array`、`Promise`、`Map`、`console` 等标准库类型开箱即用，不再依赖 `noLib: true`；没有它，多文件编译的结果无法与 `tsc` 一致

## 第二梯队：完整 tsc 体验（可按需逐步补）

- **模块格式变换（transformers 补全）**：`moduletransforms`（ESM → CommonJS 输出）、JSX 转换（`jsx`）
- **`.d.ts` 声明文件生成**：`declarations` transformer + `nodebuilder`
- **Source Map 生成**：`sourcemap` + `spanmap`
- **增量编译与 Watch**：compiler incremental/build info、`fswatch`

## 第三梯队：非核心 / 语言服务（可放最后）

- **旧版特性**：legacy decorators、ES5/ES2015 downleveling（async/await 状态机、class/spread 降级等）
- **IDE / LSP 生态**：`ls`、`lsp`、`format`、`project`、`jsonrpc`、`ipc`、`fourslash`

## 建议顺序

PR [#26](https://github.com/micromovie1/tsegg/pull/26)（checker-core）已合并。下一步先做 B4（checker 控制流收窄 + 泛型推断），然后直接进 Stage C（tsoptions + compiler.Program + CLI），就能真正用 tsegg 编译多文件 TypeScript 项目了。
