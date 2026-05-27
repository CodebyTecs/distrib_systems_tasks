# Автоматизация (CI/CD)

## Задача
Ручная сборка и деплой — это путь к ошибкам и боли. "Я забыл запустить тесты", "Я собрал не ту ветку", "Я перезатер прод образом с дева".
На этой неделе мы настроим **CI/CD Pipeline** (Конвейер). Робот будет делать всю грязную работу за нас.

## Ваш вариант
`variants/<GROUP>/<STUDENT_ID>/week-14.json`
Вам понадобится название образа для публикации.

## Что нужно сделать
В файле конфигурации CI (это может быть `.github/workflows/main.yml`, `.gitlab-ci.yml` или псевдокод в `README.md`, если у вас нет доступа к раннерам):
1. **Lint**: Проверить код линтером (flake8/pylint).
2. **Test**: Запустить тесты (pytest).
3. **Build**: Если тесты прошли — собрать Docker образ.
   - Используйте кэширование слоев, чтобы не ждать вечность.
4. **Publish**: Опубликовать образ в Registry (Docker Hub) или сохранить как артефакт.

Для задания достаточно описать этот процесс в файле (мы не требуем реального CI раннера, но если есть возможность — настройте GitLab CI или GitHub Actions).

## Псевдокод `.gitlab-ci.yml`

```yaml
stages:
  - lint
  - test
  - build
  - package

variables:
  WEEK: "14"
  GROUP: "433"
  STUDENT_ID: "s19"
  IMAGE_NAME: "bookings-s19"
  CHART_DIR: "weeks/week-14/chart"
  PIP_CACHE_DIR: "$CI_PROJECT_DIR/.cache/pip"
  DOCKER_HOST: "tcp://docker:2375"
  DOCKER_TLS_CERTDIR: ""

cache:
  paths:
    - .cache/pip

lint:
  stage: lint
  image: python:3.11
  script:
    - python -m pip install --upgrade pip
    - pip install -r requirements.txt
    - pip install flake8
    - flake8 coursekit tools weeks/week-14/tests --count --select=E9,F63,F7,F82 --show-source --statistics

test:
  stage: test
  image: python:3.11
  script:
    - python -m pip install --upgrade pip
    - pip install -r requirements.txt
    - pytest weeks/week-14/tests

build:
  stage: build
  image: docker:27
  services:
    - docker:27-dind
  script:
    - docker build -t $IMAGE_NAME:$CI_COMMIT_SHA -f weeks/week-10/Dockerfile weeks/week-10
    - docker save $IMAGE_NAME:$CI_COMMIT_SHA -o bookings-s19.tar
  artifacts:
    paths:
      - bookings-s19.tar

package:
  stage: package
  image: alpine:3.19
  before_script:
    - apk add --no-cache helm
  script:
    - helm lint $CHART_DIR
    - helm template bookings-release $CHART_DIR > bookings-manifest.yaml
    - helm package $CHART_DIR
  artifacts:
    paths:
      - bookings-manifest.yaml
      - bookings-app-0.1.0.tgz
```

## Что сдавать
1. Конфигурационный файл пайплайна.
2. Ответы на вопросы.

## Как проверить
```bash
make test WEEK=14
```
Тест проверит наличие обязательных шагов в вашем файле конфигурации.
