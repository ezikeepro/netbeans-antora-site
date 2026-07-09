# cluster-bootstrap — поднятие кластера (runbook)

Единственное место, где действия **императивны**. После этого всё управляется
через Git (ArgoCD). Порядок важен: без CNI ноды будут `NotReady`.

## Предпосылки

- Ноды провижинятся через Terraform (репо `infra`): VM в Proxmox/VMware с Talos ISO.
- Локально установлены: `talosctl`, `talhelper`, `kubectl`, `helm`, `sops`, `age`.

## Шаги

### 1. Ключ age для SOPS (секреты)

```bash
age-keygen -o age.key            # приватный ключ — хранить вне Git (в вашем менеджере)
# публичную часть (age1...) прописать в .sops.yaml всех репозиториев
```

### 2. Talos config

`talhelper` генерирует и шифрует секреты Talos, рендерит machineconfig.
Cilium ставится как CNI, встроенный kube-proxy отключён (Cilium заменяет его).

```bash
talhelper genconfig                 # из talconfig.yaml → ./clusterconfig
talhelper gensecret > talsecret.sops.yaml && sops -e -i talsecret.sops.yaml
talosctl apply-config --insecure -n 10.0.0.10 -f clusterconfig/homelab-cp1.yaml
# ... применить на все ноды ...
talosctl bootstrap -n 10.0.0.10
talosctl kubeconfig -n 10.0.0.10
```

### 3. Cilium (CNI) — до всего остального

```bash
helm repo add cilium https://helm.cilium.io
helm install cilium cilium/cilium -n kube-system \
  --set kubeProxyReplacement=true \
  --set gatewayAPI.enabled=true \
  -f cilium/values.yaml
# дождаться: kubectl get nodes → Ready
```

### 4. ArgoCD (единственный императивный деплой)

```bash
kubectl create namespace argocd
helm repo add argo https://argoproj.github.io/argo-helm
helm install argocd argo/argo-cd -n argocd -f argocd/values.yaml
```

### 5. Приватный age-ключ в кластер (для расшифровки SOPS)

```bash
kubectl -n argocd create secret generic sops-age --from-file=keys.txt=age.key
```

### 6. Запуск GitOps

```bash
kubectl apply -f ../gitops/bootstrap/root-app.yaml
```

`root-app` подтянет AppProject'ы и ApplicationSet'ы, а те развернут все сервисы.
С этого момента **всё** — через Git. ArgoCD после первичной установки берёт
управление собой на себя (добавьте `platform/argocd/` в gitops для self-management).

## Проверка

```bash
kubectl -n argocd get applications
argocd app list        # после argocd login
```
