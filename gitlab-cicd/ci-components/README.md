# ci-components — каталог переиспользуемых GitLab CI/CD Components

Вместо копипасты `.gitlab-ci.yml` по репозиториям — один каталог компонентов.
Остальные репозитории подключают их через `include: component:`.

## Компоненты

| Компонент          | Файл                            | Для чего                                        |
|--------------------|---------------------------------|-------------------------------------------------|
| `terraform`        | `templates/terraform.yml`       | fmt → validate → tflint → tfsec → plan → apply   |
| `service-build`    | `templates/service-build.yml`   | build (Kaniko) → scan (Trivy) → bump тега в gitops |
| `gitops-validate`  | `templates/gitops-validate.yml` | yamllint → kubeconform для репо `gitops`          |

## Подключение (в репозитории-потребителе)

```yaml
# .gitlab-ci.yml в репозитории infra
stages: [validate, plan, deploy]

include:
  - component: gitlab.example.com/homelab/ci-components/terraform@1
    inputs:
      stack: envs/prod
      apply: true
```

> `@1` — версия компонента (тег/ветка/`~latest`). Компоненты **не** задают
> глобальные `stages` — их объявляет потребитель (имена стадий указаны в
> заголовке каждого компонента).

Примеры готовых потребительских пайплайнов — в `examples/`.

## Публикация каталога

Чтобы компоненты были видны в CI/CD Catalog GitLab: репозиторий должен иметь
описание, а в `.gitlab-ci.yml` самого каталога — job, создающий release на тег
(см. `templates/` и документацию GitLab «CI/CD Components»).
