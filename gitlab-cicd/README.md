# GitLab CI + ArgoCD — стартовый каркас иммутабельной инфраструктуры

Этот каталог — **скелет** для переноса в ваши GitLab-репозитории. Здесь он лежит
в одном месте, чтобы удобно было посмотреть целиком; в GitLab каждую подпапку
разносите в отдельный репозиторий.

## Принцип

```
GitLab CI (push)                         ArgoCD (pull)
─────────────────                        ─────────────
lint → test → build → scan → bump tag ─▶ Git ─▶ sync ─▶ Kubernetes
```

- **CI ничего не деплоит в кластер.** Финальный шаг пайплайна сервиса — обновление
  тега образа в репозитории `gitops`. Дальше состояние подхватывает ArgoCD.
- **Git — единственный источник правды.** Руками в кластер/на серверы не ходим:
  сломалось — пересоздаём (cattle, not pets).

## Раскладка каталога → репозитории GitLab

| Папка здесь          | Репозиторий в GitLab      | Назначение                                             |
|----------------------|---------------------------|--------------------------------------------------------|
| `gitops/`            | `homelab/gitops`          | Желаемое состояние кластера. Отсюда синкает ArgoCD.     |
| `ci-components/`     | `homelab/ci-components`   | Переиспользуемые GitLab CI/CD Components (каталог).     |
| `cluster-bootstrap/` | `homelab/kubernetes`      | Bootstrap: Talos + Cilium + первичная установка ArgoCD. |

> Ваши существующие репозитории `infra`, `kubernetes`, `services/*` остаются.
> Добавляется **`gitops`** (сердце CD) и **`ci-components`** (каталог CI-шаблонов).

## Принятые умолчания (легко поменять)

| Решение          | Выбрано              | Где менять                                    |
|------------------|----------------------|-----------------------------------------------|
| Секреты          | **SOPS + age**       | `cluster-bootstrap/README.md`, appset `data`  |
| Окружения        | **ApplicationSet**   | `gitops/bootstrap/managed/appsets/*`          |
| Registry образов | **GitLab Registry**  | `ci-components/templates/service-build.yml`    |
| Сборка образов   | **Kaniko** (без DinD) | `ci-components/templates/service-build.yml`    |

## Порядок внедрения (runbook)

1. `cluster-bootstrap/` → Talos + Cilium → кластер поднят (см. его README).
2. Установить ArgoCD (единственный императивный шаг) + применить `root-app`.
3. `root-app` разворачивает `app-of-apps` → ApplicationSet'ы → все сервисы.
4. Завести `ci-components` и подключить компоненты в пайплайнах `infra` / `services/*`.
5. Сервисы переводятся на схему «CI собирает → bump тега в `gitops` → ArgoCD синкает».

## Замените плейсхолдеры перед использованием

- `gitlab.example.com` → ваш GitLab-хост
- `homelab` → ваша группа GitLab
- версии чартов/образов (`chart.version`, `talosVersion`, …) → актуальные на момент внедрения
- IP/диски/хостнеймы в `cluster-bootstrap/talos/talconfig.yaml`
