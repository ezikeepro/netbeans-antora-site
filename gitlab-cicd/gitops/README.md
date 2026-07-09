# gitops — желаемое состояние кластера

ArgoCD синкает **отсюда**. Ничего не применяется в кластер напрямую.

## Как это устроено

```
bootstrap/
├── root-app.yaml                 # ← применяется РУКАМИ один раз (kubectl apply)
└── managed/                      #   root-app рекурсивно синкает эту папку:
    ├── projects.yaml             #   AppProject'ы (границы прав по категориям)
    └── appsets/                  #   по одному ApplicationSet на категорию
        ├── platform.yaml
        ├── data.yaml
        ├── observability.yaml
        └── security.yaml
platform/  data/  observability/  security/
└── <app>/
    ├── config.yaml               # метаданные источника (chart repo/name/version, namespace)
    └── values.yaml               # Helm values для этого приложения
```

Каждый `ApplicationSet` использует **git files generator**: сканирует
`platform/*/config.yaml` (и т.д.) и на каждый найденный `config.yaml`
генерирует ArgoCD `Application`. Приложение собирается из **двух источников**
(multi-source): Helm-чарт из внешнего репозитория + `values.yaml` из этого репо.

## Добавить новое приложение

1. Создать папку `<категория>/<имя>/`.
2. Положить `config.yaml`:
   ```yaml
   appName: my-app
   namespace: my-app
   chart:
     repoURL: https://charts.example.com
     name: my-app
     version: 1.2.3
   ```
3. Положить `values.yaml` (можно пустой `{}`).
4. Закоммитить. ApplicationSet подхватит автоматически — руками ничего применять не нужно.

## Секреты (SOPS + age)

Секреты **не** храним в открытом виде. Шифруем `SOPS` с ключом `age` и кладём
зашифрованными рядом с `values.yaml` (например `secrets.enc.yaml`). ArgoCD
расшифровывает их плагином `ksops`/`argocd-vault-plugin` при рендере.
Приватный `age`-ключ живёт только в кластере (Secret `sops-age` в namespace
`argocd`), в Git его нет. Установка — см. `../cluster-bootstrap/README.md`.

## Первичное применение

```bash
kubectl apply -f bootstrap/root-app.yaml
```
Дальше всё управляется через Git.
