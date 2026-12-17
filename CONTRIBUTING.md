# Contributing to UCloud CLI

[简体中文](#贡献指南)

Anyone can open a pull request (PR) against `master`. Product owners can have changes within their product directory merged automatically after required checks pass. Run the commands below from the repository root with [Go 1.25 or later](./go.mod).

## Register as a product owner

For an existing product, append your GitHub username without `@` to `products/<product>/product.yaml`. Keep the current owners. For example, the `owners` section in [UGN’s product.yaml](./products/ugn/product.yaml) would look like this.

```yaml
owners:
  - kyler-67
  - your-github-username
```

**The check reads `owners` from the target branch.** If you add yourself, we recommend opening a separate PR such as `chore(ugn): add product owner` and waiting for it to merge. See [PR checks and merging](#pr-checks-and-merging) for approval rules.

## Add a product

1. Create `products/<product>/`. Use the same name for the directory, Go package, YAML `name` and `Metadata().Name`. Choose a valid Go package name.
2. Create `product.yaml` following [UGN’s example](./products/ugn/product.yaml). Set `name`, `owners`, `commands` (unique top-level command names) and `enabled: true`.
3. Implement the commands under `internal/<command>/` within the product. Follow [UGN’s product.go](./products/ugn/product.go) to expose `New() cli.Product` and implement [the Product interface](./pkg/cli/product.go). List the same top-level commands in `Metadata().Commands` and return their Cobra commands from `NewCommand(ctx)`.
4. Run `go run ./hack/gen-products` **before generating snapshots**. Include the generated [cmd/products.gen.go](./cmd/products.gen.go) in the PR. Re-run the generator when enabling or disabling products.
5. [Generate both snapshots and run the checks](#generate-snapshots-and-test). Submit the product directory and registry together for platform review.

## Change an existing product

| Change | Files to edit | What to generate |
| --- | --- | --- |
| Add a subcommand such as `ucloud ugn list` | Put its constructor in a separate file like [list.go](./products/ugn/internal/ugn/list.go) and call `cmd.AddCommand(newList(ctx))` in the [parent command](./products/ugn/internal/ugn/cmd.go). Keep the top-level command list unchanged. | Product snapshots |
| Add a top-level command such as `ucloud ext` | Create `internal/<command>/`. Update `commands` in [product.yaml](./products/eip/product.yaml), plus `Metadata().Commands` and `NewCommand(ctx)` in [product.go](./products/eip/product.go). EIP exposes both `eip` and `ext`. | Product snapshots |
| Change command names, `Use`, `Short`, flag names, defaults, required flags or completion candidates | Update the command and its tests. | Product snapshots |
| Change only business logic, flag descriptions or owners | Update the implementation and tests, or the owner list. | None |

## Generate snapshots and test

For a new product or an intentional command change, replace `ugn` with the **product directory name**. For example, use `eip` for `ucloud ext`.

```sh
product=ugn
WRITE_CMDTREE_GOLDEN=1 go test ./hack/snapshot -run "^TestProductGoldens$/^${product}$" -count=1 -v
WRITE_COMPLETION_GOLDEN=1 go test ./hack/snapshot -run "^TestProductCompletionGoldens$/^${product}$" -count=1 -v
git status --short -- "products/$product/testdata"
```

Confirm both tests report writing files under `products/<product>/testdata/`. Review and commit the new or changed `cmdtree.golden` and `completion.golden` with the code. Normal tests only compare snapshots. If you see `golden mismatch`, check that the change is intentional before regenerating.

Run these checks before submitting code. Set `product` to the directory you changed.

```sh
product=ugn
go run ./hack/check-product
go build ./...
go vet ./...
go test "./products/$product/..." ./pkg/... ./cmd/internal/... ./hack/... -count=1
git status --short
```

If `check-product` reports an outdated `cmd/products.gen.go`, run `go run ./hack/gen-products` and review the diff. If it reports a command mismatch, compare `product.yaml` with `Metadata().Commands` in `product.go`.

## PR checks and merging

Use a Conventional Commit title such as `feat(ugn): add a subcommand`. Describe the behavior change and how you tested it. Check the PR’s **Checks** tab for [PR Gate](./.github/workflows/pr-gate.yml) results.

- **Automatic merge.** The PR author is already an owner on `master`, all changes stay within that one product directory, and `product.yaml` stays in place. [Auto Merge](./.github/workflows/auto-merge.yml) enables squash merging once required checks pass. Draft status and the `do-not-merge/hold` label pause it.
- **Platform review.** New or removed products, non-owner PRs, cross-product changes and files outside a product directory require platform review. Check the `owner-gate` log for the reason. Unless the author has `admin` or `maintain` permissions, an administrator must approve the latest commit. Pushing another commit requires fresh approval.

## 贡献指南

任何人都可以向 `master` 提交 Pull Request（PR）。产品负责人（owner）只修改自己产品目录时，PR 可以在必需检查通过后自动合并。以下命令均在仓库根目录执行，需要 [Go 1.25 或更高版本](./go.mod)。

### 登记产品负责人

已有产品的负责人在 `products/<产品名>/product.yaml` 中登记。以 [UGN 的 product.yaml](./products/ugn/product.yaml) 为例，保留原有成员，在 `owners` 末尾追加你的 GitHub 用户名，省略 `@` 前缀。

```yaml
owners:
  - kyler-67
  - your-github-username
```

**检查以目标分支的 `owners` 为准。** 如果你自己申请加入，建议单独提交登记 PR，例如 `chore(ugn): 添加产品负责人`。等该 PR 合并后，再用已登记的账号提交产品改动。审批规则见[提交与合并](#提交与合并)。

### 新增产品目录

1. 创建 `products/<产品名>/`。选择合法的 Go 包名，让目录名、Go 包名、YAML 的 `name` 和 `Metadata().Name` 保持一致。
2. 参考 [UGN 的 product.yaml](./products/ugn/product.yaml) 创建 `product.yaml`，填写 `name`、`owners`、`commands` 和 `enabled: true`。`commands` 只列出一级命令，名称不能与平台或其他产品的命令重复。
3. 在产品目录下的 `internal/<命令名>/` 实现命令。参考 [UGN 的 product.go](./products/ugn/product.go) 提供 `New() cli.Product` 并实现 [Product 接口](./pkg/cli/product.go)。`Metadata().Commands` 要与 YAML 的 `commands` 一致，`NewCommand(ctx)` 要返回所有对应的 Cobra 命令。
4. **先运行 `go run ./hack/gen-products` 生成注册表，再生成快照。** 将生成的 [cmd/products.gen.go](./cmd/products.gen.go) 一并提交。启用或停用产品时也要重新生成注册表。
5. 按下文[生成快照并自查](#生成快照并自查)，将产品目录和注册表放在同一个 PR 中，走平台审核。

### 为已有产品新增或修改命令

| 改动 | 需要修改的文件 | 需要生成的文件 |
| --- | --- | --- |
| 新增子命令，例如 `ucloud ugn list` | 参考 [list.go](./products/ugn/internal/ugn/list.go) 单独创建命令文件，在[父命令](./products/ugn/internal/ugn/cmd.go)中调用 `cmd.AddCommand(newList(ctx))`。无需改一级命令清单。 | 产品快照 |
| 新增一级命令，例如 `ucloud ext` | 创建 `internal/<命令名>/`，同步修改 [product.yaml](./products/eip/product.yaml) 的 `commands` 和 [product.go](./products/eip/product.go) 的 `Metadata().Commands`、`NewCommand(ctx)`。EIP 同时提供 `eip` 和 `ext` 两个一级命令。 | 产品快照 |
| 修改命令名称、`Use`、`Short`、flag 名称、默认值、必填状态或补全候选项 | 更新命令实现和测试。 | 产品快照 |
| 只修改业务逻辑、flag 描述或负责人 | 更新实现和测试，或修改 `owners`。 | 无 |

### 生成快照并自查

新增产品或有意修改命令时，把下面的 `ugn` 换成**产品目录名**。例如修改 `ucloud ext` 时，填写 `eip`。

```sh
product=ugn
WRITE_CMDTREE_GOLDEN=1 go test ./hack/snapshot -run "^TestProductGoldens$/^${product}$" -count=1 -v
WRITE_COMPLETION_GOLDEN=1 go test ./hack/snapshot -run "^TestProductCompletionGoldens$/^${product}$" -count=1 -v
git status --short -- "products/$product/testdata"
```

确认两条测试都输出了写入 `products/<产品名>/testdata/` 的记录。检查命令树快照 `cmdtree.golden` 和补全快照 `completion.golden`，把新增或有变化的文件和代码一起提交。普通测试只比对快照。遇到 `golden mismatch` 时，先确认差异符合预期，再重新生成。

提交代码前，将 `product` 设为本次修改的产品目录名，执行以下检查。

```sh
product=ugn
go run ./hack/check-product
go build ./...
go vet ./...
go test "./products/$product/..." ./pkg/... ./cmd/internal/... ./hack/... -count=1
git status --short
```

如果 `check-product` 提示 `cmd/products.gen.go` 已过期，运行 `go run ./hack/gen-products` 并检查差异。如果提示一级命令清单不一致，核对 `product.yaml` 的 `commands` 和 `product.go` 的 `Metadata().Commands`。

### 提交与合并

PR 标题遵循 Conventional Commits 格式，例如 `feat(ugn): 新增子命令`。在描述中写清行为变化和测试方法，在 **Checks** 页查看 [PR Gate](./.github/workflows/pr-gate.yml) 的检查结果。

- 如果 PR 作者已在 `master` 的 `owners` 中，所有改动都在该产品目录内，且保留原路径下的 `product.yaml`，[Auto Merge](./.github/workflows/auto-merge.yml) 会启用**自动合并**。必需检查通过后，GitHub 执行 Squash and merge。草稿状态或 `do-not-merge/hold` 标签会暂停自动合并。
- 新增或移除产品、非 owner 提交、跨产品改动、修改产品目录外的文件都走**平台审核**。可在 `owner-gate` 日志中查看原因。除非作者有仓库的 `admin` 或 `maintain` 权限，否则需要管理员批准最新提交。批准后再推送新提交，需要重新审批。
