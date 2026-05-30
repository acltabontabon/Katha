package com.katha.config;

import com.katha.storage.MigrationRunner;
import javax.sql.DataSource;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.sqlite.SQLiteConfig;
import org.sqlite.SQLiteDataSource;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.transaction.support.TransactionTemplate;

/**
 * Opens the Katha SQLite database at the app-data path with the same pragmas as the Go app
 * (WAL journal, foreign keys on, 5s busy timeout) and runs the schema migrations at startup.
 */
@Configuration
public class DatabaseConfig {

    private static final Logger log = LoggerFactory.getLogger(DatabaseConfig.class);

    @Bean(name = "kathaDatabasePath")
    public String kathaDatabasePath(AppPaths paths) {
        return paths.resolve("katha.db").toAbsolutePath().toString();
    }

    @Bean
    public DataSource dataSource(@org.springframework.beans.factory.annotation.Qualifier("kathaDatabasePath") String dbPath) {
        SQLiteConfig config = new SQLiteConfig();
        config.setJournalMode(SQLiteConfig.JournalMode.WAL);
        config.enforceForeignKeys(true);
        config.setBusyTimeout(5000);
        SQLiteDataSource ds = new SQLiteDataSource(config);
        ds.setUrl("jdbc:sqlite:" + dbPath);
        log.info("Katha SQLite database at {}", dbPath);
        return ds;
    }

    @Bean
    public MigrationRunner migrationRunner(JdbcTemplate jdbc, TransactionTemplate tx) {
        MigrationRunner runner = new MigrationRunner(jdbc, tx);
        runner.run();
        return runner;
    }
}
