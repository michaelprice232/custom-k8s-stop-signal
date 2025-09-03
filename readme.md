# custom-k8s-stop-signal

Demo of using a custom stop signal in a Kubernetes container via the `STOPSIGNAL` directive in a Dockerfile 
([docs](https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/#pod-termination)).

This overrides the default `SIGTERM` signal sent to a container by the kubelet when it is being terminated, allowing for custom shutdown behavior.
This must be supported by the container runtime, which is the case for `Containerd`.

FYI this functionality will be [natively supported](https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/#pod-termination-stop-signals) in K8s once the `ContainerStopSignals` feature gate is enabled (currently in alpha as of v1.33).

```dockerfile
# Dockerfile: Send a SIGUSR1 rather than SIGTERM to the container on shutdown
STOPSIGNAL SIGUSR1
```


## Run

Using a Docker Desktop Kubeadm cluster (or similar) we can utilise the local Docker build cache (imagePullPolicy = Never):

```bash
docker build -t custom-stop-signal:1 .

kubectl apply -f k8s-deployment.yaml

# Tail the app logs in another shell so we can see the received shutdown signal
kubectl logs -l app=custom-stop-signal -f

# Delete a pod to ensure SIGUSR1 rather than SIGTERM is sent to the container
kubectl delete pods -l app=custom-stop-signal
```

