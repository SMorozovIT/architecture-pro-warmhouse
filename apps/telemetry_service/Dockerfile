FROM eclipse-temurin:21-jdk-alpine AS builder

WORKDIR /app

COPY TelemetryServiceApp.java .

RUN javac TelemetryServiceApp.java

FROM eclipse-temurin:21-jre-alpine

RUN apk --no-cache add wget

WORKDIR /app

COPY --from=builder /app/*.class ./

EXPOSE 8082

CMD ["java", "TelemetryServiceApp"]
