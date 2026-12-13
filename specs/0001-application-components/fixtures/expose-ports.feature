Feature: Expose ports
  A component that declares ports is reachable inside the cluster through a
  Service named after it. A component without ports is not exposed.

  @wip
  Scenario: A component with a port gets a Service
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      | port |
      | web  | stateless | nginx:1.27 | 80   |
    Then the Services are:
      | name | type      |
      | web  | ClusterIP |
    And the Service "web" exposes the ports:
      | name | port | target port | protocol |
      |      | 80   | 80          | TCP      |
    And the container of the Deployment "web" has the ports:
      | name | container port | protocol |
      |      | 80             | TCP      |

  @wip
  Scenario: Several named ports are exposed by one Service
    When the application developer applies the Application:
      """yaml
      apiVersion: katamaran.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: api
            type: stateless
            properties:
              image: registry.example.com/api:2.0
              ports:
                - port: 8080
                  name: http
                - port: 9090
                  name: metrics
      """
    Then the Service "api" exposes the ports:
      | name    | port | target port | protocol |
      | http    | 8080 | 8080        | TCP      |
      | metrics | 9090 | 9090        | TCP      |

  @wip
  Scenario: A component without ports gets no Service
    When the application developer applies the Application "shop" with the components:
      | name   | type      | image                           |
      | mailer | stateless | registry.example.com/mailer:1.4 |
    Then the Deployments are:
      | name   | image                           | replicas |
      | mailer | registry.example.com/mailer:1.4 | 1        |
    And there are no Services

  @wip
  Scenario: Another component reaches a component by its name
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      | port |
      | web  | stateless | nginx:1.27 | 80   |
    Then a pod in the namespace gets an answer from "http://web:80"
