# Kubernetes-Native CI/CD Orchestrator

A Kubernetes-native CI/CD control plane built in Go that models software delivery pipelines as custom Kubernetes resources. Instead of relying on external CI platforms, the orchestrator leverages Kubernetes reconciliation to execute build, test, and deployment stages as Kubernetes Jobs.

> **Status:** 🚧 In Development

---

## Overview

Traditional CI systems are workflow-driven—they execute predefined scripts when an event occurs. This project explores a Kubernetes-native approach where CI pipelines become declarative resources managed by the Kubernetes control plane.

A Git push triggers the creation of a `Pipeline` Custom Resource. The controller continuously reconciles the desired state with the cluster's actual state by creating and monitoring Kubernetes Jobs for each pipeline stage.

The architecture embraces Kubernetes principles:

- Declarative APIs
- Reconciliation loops
- Event-driven execution
- Idempotent operations
- Native observability

---

## Features

- Custom `Pipeline` CRD
- Kubernetes controller built with `controller-runtime`
- Sequential pipeline execution
- Build, Test and Deploy stages
- Kubernetes Jobs for stage execution
- Pipeline status reconciliation
- Retry handling
- Owner references and garbage collection
- Finalizers for cleanup
- Prometheus metrics
- Git webhook integration
- Kaniko-based container image builds
- Optional ArgoCD deployment integration

---

# Architecture

```
                     Git Push
                        │
                        ▼
                Git Webhook Server
                        │
                        ▼
              Pipeline Custom Resource
                        │
              (Desired State Stored)
                        │
                        ▼
             Kubernetes Controller
                 Reconcile Loop
                        │
        ┌───────────────┼────────────────┐
        ▼               ▼                ▼
   Build Job       Test Job       Deploy Job
        │               │                │
        └───────────────┼────────────────┘
                        ▼
              Pipeline Status Updated
                        │
                        ▼
             Prometheus Metrics Exporter
```

---

# Repository Structure

```
ci-orchestrator/
├── api/
│   └── v1/
│       ├── pipeline_types.go
│       └── groupversion_info.go
│
├── controllers/
│   └── pipeline_controller.go
│
├── internal/
│   ├── executor/
│   ├── git/
│   ├── jobs/
│   ├── metrics/
│   └── status/
│
├── config/
│   ├── crd/
│   ├── rbac/
│   ├── manager/
│   └── samples/
│
├── Dockerfile
├── Makefile
├── main.go
└── README.md
```

---

# Pipeline Lifecycle

```
Git Push
    │
    ▼
Webhook receives event
    │
    ▼
Pipeline CR created
    │
    ▼
Controller reconciles resource
    │
    ▼
Build Job created
    │
    ▼
Build Successful?
      │
  ┌───┴────┐
  │        │
 No       Yes
  │        ▼
Failed   Test Job
             │
             ▼
     Tests Successful?
         │
     ┌───┴────┐
     │        │
    No       Yes
     │        ▼
 Failed   Deploy Job
                │
                ▼
         Pipeline Complete
```

---

# Example Pipeline

```yaml
apiVersion: cicd.prk.dev/v1
kind: Pipeline
metadata:
  name: sample-pipeline

spec:
  repository: https://github.com/user/sample-app
  branch: main

  stages:

    - name: Build
      type: build
      image: golang:1.24
      command:
        - go
        - build
        - ./...

    - name: Test
      type: test
      image: golang:1.24
      command:
        - go
        - test
        - ./...

    - name: Deploy
      type: deploy
      image: bitnami/kubectl
      command:
        - kubectl
        - apply
        - -f
        - deployment.yaml
```

---

# Controller Responsibilities

The controller continuously reconciles every Pipeline resource.

Responsibilities include:

- Watching Pipeline CRDs
- Creating Kubernetes Jobs
- Monitoring Job execution
- Updating Pipeline status
- Handling retries
- Garbage collection
- Cleaning resources using finalizers
- Exposing operational metrics

---

# Current Roadmap

## Phase 1

- [ ] Kubebuilder project setup
- [ ] Pipeline CRD
- [ ] Pipeline status
- [ ] Controller scaffold

---

## Phase 2

- [ ] Build stage execution
- [ ] Kubernetes Jobs
- [ ] Status reconciliation
- [ ] Retry handling

---

## Phase 3

- [ ] Test stage
- [ ] Deploy stage
- [ ] Sequential execution
- [ ] Pipeline conditions

---

## Phase 4

- [ ] Git webhook server
- [ ] Automatic Pipeline creation
- [ ] Event validation
- [ ] Repository cloning

---

## Phase 5

- [ ] Kaniko builds
- [ ] Prometheus metrics
- [ ] ArgoCD integration
- [ ] Pipeline history

---

# Tech Stack

| Category | Technologies |
|-----------|-------------|
| Language | Go |
| Framework | controller-runtime |
| Kubernetes | client-go, CRDs, Jobs |
| Container Builds | Kaniko |
| Deployment | Kubernetes, ArgoCD |
| Observability | Prometheus |
| Runtime | Docker |
| API | Kubebuilder |

---

# Learning Objectives

This project explores several Kubernetes and distributed systems concepts:

- Kubernetes Operators
- Custom Resource Definitions
- Kubernetes reconciliation patterns
- Event-driven architecture
- Controller-runtime
- Kubernetes Jobs
- Owner references
- Finalizers
- Idempotent controllers
- Declarative APIs
- Control plane design
- GitOps principles

---

# Future Enhancements

- Parallel stage execution
- DAG-based pipelines
- Pipeline templates
- Secrets management
- Multi-cluster deployments
- Artifact caching
- Pipeline logs API
- Web dashboard
- Notifications
- Rollback support

---

# Inspiration

This project draws inspiration from Kubernetes-native systems such as:

- Argo Workflows
- Argo CD
- Tekton Pipelines
- Flux CD
- Kubernetes Operators

while focusing on building a lightweight CI/CD control plane from first principles for learning and experimentation.

---

# License

MIT License
