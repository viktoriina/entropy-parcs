# Cloud Computing Lab

> Shannon entropy with PARCS.

## Docker Image

Authenticate with DockerHub:
```bash
docker login
```

Build:
```bash
docker buildx build --platform=linux/amd64 -t kondratiukviktoriia/entropy-runner-parcs:latest ./runner
docker buildx build --platform=linux/amd64 -t kondratiukviktoriia/entropy-service-parcs:latest ./service
```

Push:
```bash
docker push kondratiukviktoriia/entropy-runner-parcs:latest
docker push kondratiukviktoriia/entropy-service-parcs:latest
```

Or combined:
```bash
docker buildx build --platform=linux/amd64 -t kondratiukviktoriia/entropy-runner-parcs:latest --push ./runner
docker buildx build --platform=linux/amd64 -t kondratiukviktoriia/entropy-service-parcs:latest --push ./service
```

## Launch in PARCS

```bash
gcloud compute ssh leader

sudo docker service create \
    --name runner3 \
    --network parcs \
    --restart-condition none \
    --env LEADER_URL=tcp://10.186.0.5:4321 \
    --env WORKERS=3 \
    --env SIZE=1048576 \
    --env SERVICE_IMAGE=kondratiukviktoriia/entropy-service-parcs:latest \
    kondratiukviktoriia/entropy-runner-parcs:latest
```