# GKE deployment plan (low cost)

**Status: plan only. No Google Cloud resources have been created.**
Prices were checked on 25 December 2026 for `us-central1`, in USD, before tax.

## 1. The approach

- One **zonal GKE Standard cluster** with one **Spot** `e2-standard-2` node (2 vCPU, 8 GB).
- MongoDB, RabbitMQ and Jaeger stay in the cluster, using the manifests we already have.
- You open the app through `kubectl port-forward`. There is no load balancer, domain or public URL.
- The cluster exists only while you use it: pause it between sessions, delete it when finished.

**Why port-forward?** It is free, and the app already expects `localhost:3000` and
`localhost:8081`, so the web app, CORS and Stripe return pages need no changes. It is also
safer: the gateway has no login, and its `/internal/...` endpoints would be open to anyone
if it were public.

**Why this node?** The cheaper `e2-medium` (about 1 usable CPU) is too small once GKE's own
system pods are added.

**Why Spot?** It costs about 40% less. Google can stop the node at any time; GKE then replaces
it. MongoDB data survives on its disk, but RabbitMQ messages and Jaeger traces are lost and
the services need a restart (step 7).

## 2. Expected cost

| Item | Spot | On-demand |
| --- | --- | --- |
| Cluster management ($0.10/hour) | $0 (covered by the free tier) | $0 (covered by the free tier) |
| `e2-standard-2` node | $0.0402/hour | $0.0670/hour |
| Node external IP | $0.0025/hour | $0.0050/hour |
| 30 GB standard boot disk (at most) | $0.0016/hour | $0.0016/hour |
| **Total while running** | **about $0.045/hour** | **about $0.075/hour** |
| One 3-hour session | about $0.14 | about $0.23 |
| Left on for a whole month | about $32 | about $54 |

- The free tier is a $74.40 monthly credit per billing account. It covers the management fee of
  **one** zonal cluster, so never run two, and never choose a regional cluster.
- Artifact Registry is free up to 0.5 GB, then $0.10 per GB per month. The MongoDB disk also
  costs $0.10 per GB per month. Expect cents for both.
- New customers get a $300 credit for 90 days. **Google does not charge you when the trial ends
  unless you upgrade to a paid account**, so staying on the trial is the best spending limit.
- Node prices come from third-party price lists and Spot prices change. Check the
  [pricing calculator](https://cloud.google.com/products/calculator) before creating anything.

## 3. Changes needed in this repo first

These cost nothing. Do them before creating any cloud resources.

1. **`services/trip/Dockerfile`**: the final image has no CA certificates, so HTTPS calls to
   OSRM fail. Add the line the payment image already has to the final stage:
   `COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/`
2. **`web/Dockerfile`**: it only runs the development server. Name the current stage `dev`, then
   add a build stage (`npm run build`) and a final stage (`next start`).
   In `Tiltfile`, set `target="dev"` for web so local development stays the same.
3. **`infra/k8s/kustomization.yaml`** (new): lists the eight existing manifests. Tilt ignores it.
4. **`infra/gke/kustomization.yaml`** (new): the differences for GKE only:
   - image names point to Artifact Registry
   - the two development-password Secrets are removed, because real ones are created in step 6
   - CPU requests for the gateway, RabbitMQ and web drop to `100m`, so everything fits on one node

Commit these before building, because images are tagged with the commit ID.

## 4. Set up Google Cloud and the budget alert

**Create the budget before the cluster.**

1. Create a Google Cloud account and a billing account in the
   [console](https://console.cloud.google.com). Stay on the free trial.
2. Install the [gcloud CLI](https://cloud.google.com/sdk/docs/install), open a new PowerShell
   window and sign in:

   ```powershell
   gcloud auth login
   gcloud components install gke-gcloud-auth-plugin
   ```

3. Set these values. **Repeat this block in every new PowerShell window.** The project ID must
   be unique across all of Google Cloud.

   ```powershell
   $PROJECT = "rideshare-CHANGE-ME"
   $BILLING = "XXXXXX-XXXXXX-XXXXXX"   # from: gcloud billing accounts list
   $ZONE = "us-central1-a"
   $REPO = "us-central1-docker.pkg.dev/$PROJECT/rideshare"
   ```

4. Create a project used only for RideShare, so one command can delete everything later:

   ```powershell
   gcloud projects create $PROJECT
   gcloud billing projects link $PROJECT --billing-account=$BILLING
   gcloud config set project $PROJECT
   gcloud services enable compute.googleapis.com container.googleapis.com artifactregistry.googleapis.com billingbudgets.googleapis.com
   ```

5. Create a budget of 10 per month in your billing currency:

   ```powershell
   gcloud billing budgets create --billing-account=$BILLING --display-name="RideShare" --budget-amount=10 --calendar-period=month --filter-projects="projects/$PROJECT" --credit-types-treatment=exclude-all-credits --threshold-rule="percent=0.25" --threshold-rule="percent=0.5" --threshold-rule="percent=0.9" --threshold-rule="percent=1.0" --threshold-rule="percent=1.0,basis=forecasted-spend"
   ```

   If your currency is not USD, change `10` to a similar amount in your currency.

   `exclude-all-credits` matters: otherwise trial credits hide your usage and no alert is sent.
   It also counts the $0.10/hour management fee that the free tier pays, so the alerts arrive
   early. That is the safe direction.

6. Check it in **Billing > Budgets & alerts**. Emails go to billing administrators.

> **A budget only sends emails. It does not stop spending**, and alerts can be hours late.
> Your real protections are the free trial, one small node, and the cleanup steps below.
> Google documents a way to switch billing off automatically, but it shuts everything down and
> can permanently delete data, so this plan leaves it out.

## 5. Create the image repository and cluster

**Billing starts here.**

1. Create the image repository:

   ```powershell
   gcloud artifacts repositories create rideshare --repository-format=docker --location=us-central1
   gcloud auth configure-docker us-central1-docker.pkg.dev
   ```

2. Create a service account for the node that can only run GKE and pull images:

   ```powershell
   $NODE_SA = "rideshare-node@$PROJECT.iam.gserviceaccount.com"
   gcloud iam service-accounts create rideshare-node
   gcloud projects add-iam-policy-binding $PROJECT --member="serviceAccount:$NODE_SA" --role="roles/container.defaultNodeServiceAccount"
   gcloud artifacts repositories add-iam-policy-binding rideshare --location=us-central1 --member="serviceAccount:$NODE_SA" --role="roles/artifactregistry.reader"
   ```

3. Build and push the images. Run them **one at a time**: building web can overload Docker
   Desktop and restart your local pods.

   ```powershell
   $TAG = git rev-parse --short HEAD
   foreach ($s in "api-gateway", "trip", "driver", "payment") {
     docker build --platform linux/amd64 -f "services/$s/Dockerfile" -t "$REPO/${s}:$TAG" .
     docker push "$REPO/${s}:$TAG"
   }
   docker build --platform linux/amd64 -t "$REPO/web:$TAG" web
   docker push "$REPO/web:$TAG"
   ```

4. Create the cluster. Logging and monitoring are kept to the system minimum:

   ```powershell
   gcloud container clusters create rideshare --zone=$ZONE --num-nodes=1 --machine-type=e2-standard-2 --spot --disk-type=pd-standard --disk-size=30 --service-account=$NODE_SA --logging=SYSTEM --monitoring=SYSTEM --no-enable-managed-prometheus
   ```

5. Name the new context `gke`, then switch back to your local cluster. Every GKE command below
   uses `--context gke`, so you can't change the wrong cluster by accident:

   ```powershell
   gcloud container clusters get-credentials rideshare --zone=$ZONE
   kubectl config rename-context "gke_${PROJECT}_${ZONE}_rideshare" gke
   kubectl config use-context docker-desktop
   ```

## 6. Deploy

1. Create the passwords. They use only letters and digits because they become part of a URL:

   ```powershell
   $p = [guid]::NewGuid().ToString("N")
   kubectl --context gke create secret generic rabbitmq-credentials --from-literal=username=rideshare --from-literal=password=$p
   $p = [guid]::NewGuid().ToString("N")
   kubectl --context gke create secret generic mongodb-credentials --from-literal=username=rideshare --from-literal=password=$p
   ```

2. Add the Stripe **test** key. Roll the old one in the Stripe dashboard first, because it was
   pasted into a chat. Rolling it also means updating your local Secret.

   ```powershell
   $k = Read-Host "Paste the sk_test key"
   kubectl --context gke create secret generic stripe-credentials --from-literal=secret-key=$k
   Remove-Variable k, p
   ```

3. Put your project ID and image tag into `infra/gke/kustomization.yaml`, preview, then deploy:

   ```powershell
   kubectl --context gke diff -k infra/gke
   kubectl --context gke apply -k infra/gke
   ```

4. Wait for RabbitMQ and MongoDB, then restart the services. **Don't skip this:** if the gateway
   or trip service starts before RabbitMQ, it keeps running without messaging.

   ```powershell
   kubectl --context gke rollout status deploy/rabbitmq
   kubectl --context gke rollout status statefulset/mongodb
   kubectl --context gke rollout restart deploy/api-gateway deploy/trip deploy/driver deploy/payment
   kubectl --context gke get pods
   ```

## 7. Test it

1. Stop anything local using ports 3000, 8081 or 16686 (the web dev server, Tilt and
   port-forwards). Otherwise you will be testing the local app by mistake.
2. Run each of these in its own terminal:

   ```powershell
   kubectl --context gke port-forward service/web 3000:3000
   ```

   ```powershell
   kubectl --context gke port-forward service/api-gateway 8081:8081
   ```

   ```powershell
   kubectl --context gke port-forward service/jaeger 16686:16686
   ```

3. For payments, forward Stripe's webhook. Stripe needs no public URL for this:

   ```powershell
   stripe listen --forward-to localhost:8081/webhook/stripe
   ```

   In another terminal, save its signing secret and restart the gateway. Then restart the
   gateway port-forward, because it stops when the pod is replaced:

   ```powershell
   $s = stripe listen --print-secret
   kubectl --context gke patch secret stripe-credentials -p "stringData: {webhook-secret: $s}"
   kubectl --context gke rollout restart deploy/api-gateway
   ```

4. Open `http://localhost:3000/driver` and `http://localhost:3000/rider` in separate browsers.
   Book, accept, and pay with Stripe's test card `4242 4242 4242 4242`.
5. Check the traces at `http://localhost:16686`.

**If a Spot node is replaced**, wait for RabbitMQ to be ready, then run the
`rollout restart` command from step 6.4 again and restart the port-forwards.
If Spot nodes are unavailable, recreate the cluster without `--spot`.

## 8. Pause between sessions

This removes the node but keeps the cluster and MongoDB data. You then pay only for the
MongoDB disk and stored images, which is cents per month.

```powershell
gcloud container clusters resize rideshare --node-pool=default-pool --num-nodes=0 --zone=$ZONE
```

To resume, use `--num-nodes=1`, then repeat step 6.4.

## 9. Clean up

**This permanently deletes the trips and fares stored in GKE.** Follow this order: deleting only
the cluster can leave the MongoDB disk behind, and it keeps costing money.

1. Delete the app, then the MongoDB claim, which deletes its disk. The cluster needs a running
   node for this, so resume it first if it is paused.

   ```powershell
   kubectl --context gke delete -k infra/gke
   kubectl --context gke delete pvc data-mongodb-0
   kubectl --context gke get pv
   ```

   Repeat the last command until it says `No resources found`.

2. Delete the cluster and the images:

   ```powershell
   gcloud container clusters delete rideshare --zone=$ZONE
   gcloud artifacts repositories delete rideshare --location=us-central1
   ```

3. Check that nothing billable is left. Every list should be empty:

   ```powershell
   gcloud container clusters list
   gcloud compute instances list
   gcloud compute disks list
   gcloud compute addresses list
   gcloud compute forwarding-rules list
   gcloud artifacts repositories list
   ```

4. When you are completely finished, delete the project. This is the safest final step, because
   it removes anything you missed:

   ```powershell
   gcloud projects delete $PROJECT
   kubectl config delete-context gke
   ```

5. Look at **Billing > Reports** two days later to confirm that costs have stopped.

## 10. Not included

A public URL would need a load balancer (roughly $18 or more per month; not checked), a domain
with HTTPS, a login, and blocking `/internal/...`. It would also need the web app, CORS and
Stripe return URLs changed. Treat that as a separate project.

## Sources

- [GKE pricing](https://cloud.google.com/kubernetes-engine/pricing)
- [Network pricing](https://cloud.google.com/vpc/network-pricing)
- [Disk pricing](https://cloud.google.com/compute/disks-image-pricing)
- [Artifact Registry pricing](https://cloud.google.com/artifact-registry/pricing)
- [Free trial and free tier](https://docs.cloud.google.com/free/docs/free-cloud-features)
- [Budgets](https://docs.cloud.google.com/billing/docs/how-to/budgets)
- [Deleting a cluster](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/deleting-a-cluster)
- Node prices: [gcloud-compute.com](https://gcloud-compute.com/us-central1/e2-standard-2.html)
  and [economize.cloud](https://www.economize.cloud/resources/gcp/pricing/compute-engine/e2-standard-2/)
