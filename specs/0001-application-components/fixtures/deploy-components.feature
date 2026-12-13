Feature: Deploy components
  Each component of an Application becomes a Deployment, named after the
  component, that runs its image.

  @wip
  Scenario: A component becomes a Deployment
    When the application developer applies the Application:
      """yaml
      apiVersion: katamaran.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: web
            type: stateless
            properties:
              image: nginx:1.27
              replicas: 2
      """
    Then the Deployments are:
      | name | image      | replicas |
      | web  | nginx:1.27 | 2        |

  @wip
  Scenario: Each component becomes its own Deployment
    When the application developer applies the Application "shop" with the components:
      | name   | type      | image                           | replicas |
      | web    | stateless | nginx:1.27                      | 2        |
      | mailer | stateless | registry.example.com/mailer:1.4 | 1        |
    Then the Deployments are:
      | name   | image                           | replicas |
      | web    | nginx:1.27                      | 2        |
      | mailer | registry.example.com/mailer:1.4 | 1        |

  @wip
  Scenario: Replicas default to one
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    Then the Deployments are:
      | name | image      | replicas |
      | web  | nginx:1.27 | 1        |

  @wip
  Scenario: Environment variables are set on the container
    When the application developer applies the Application:
      """yaml
      apiVersion: katamaran.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: mailer
            type: stateless
            properties:
              image: registry.example.com/mailer:1.4
              env:
                - name: SMTP_HOST
                  value: smtp.example.com
                - name: SMTP_PORT
                  value: "587"
      """
    Then the container of the Deployment "mailer" has the environment:
      | name      | value            |
      | SMTP_HOST | smtp.example.com |
      | SMTP_PORT | 587              |

  @wip
  Scenario: Created resources are labelled and owned by the Application
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      | port |
      | web  | stateless | nginx:1.27 | 80   |
    Then the resources are:
      | kind       | name | owner            |
      | Deployment | web  | Application/shop |
      | Service    | web  | Application/shop |
    And the Deployment "web", its pods and the Service "web" have the labels:
      | label                        | value     |
      | katamaran.io/application     | shop      |
      | katamaran.io/component       | web       |
      | app.kubernetes.io/managed-by | katamaran |
      | app.kubernetes.io/part-of    | shop      |
    And the Deployment "web" and the Service "web" select the pods with only the labels:
      | label                    | value |
      | katamaran.io/application | shop  |
      | katamaran.io/component   | web   |
