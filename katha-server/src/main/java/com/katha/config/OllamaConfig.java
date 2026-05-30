package com.katha.config;

import java.net.http.HttpClient;
import java.time.Duration;
import org.springframework.ai.ollama.OllamaChatModel;
import org.springframework.ai.ollama.api.OllamaApi;
import org.springframework.ai.ollama.api.OllamaChatOptions;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.context.annotation.Primary;
import org.springframework.http.client.JdkClientHttpRequestFactory;
import org.springframework.web.client.RestClient;

/**
 * Wires Spring AI's Ollama client with a long read timeout — local chapter generation routinely runs
 * well past default HTTP timeouts (the chapter call is given up to 180s). Overrides the
 * auto-configured {@link OllamaApi}/{@link OllamaChatModel} so the timeout actually applies.
 */
@Configuration
public class OllamaConfig {

    @Value("${spring.ai.ollama.base-url:http://127.0.0.1:11434}")
    private String baseUrl;

    @Value("${spring.ai.ollama.chat.options.model:qwen3:8b}")
    private String defaultModel;

    @Bean
    @Primary
    public OllamaApi ollamaApi() {
        HttpClient jdk = HttpClient.newBuilder().connectTimeout(Duration.ofSeconds(10)).build();
        JdkClientHttpRequestFactory factory = new JdkClientHttpRequestFactory(jdk);
        factory.setReadTimeout(Duration.ofSeconds(240));
        RestClient.Builder restClient = RestClient.builder().requestFactory(factory);
        return OllamaApi.builder().baseUrl(baseUrl).restClientBuilder(restClient).build();
    }

    @Bean
    @Primary
    public OllamaChatModel ollamaChatModel(OllamaApi ollamaApi) {
        return OllamaChatModel.builder()
                .ollamaApi(ollamaApi)
                .defaultOptions(OllamaChatOptions.builder().model(defaultModel).build())
                .build();
    }

    public String defaultModel() {
        return defaultModel;
    }

    public String baseUrl() {
        return baseUrl;
    }
}
