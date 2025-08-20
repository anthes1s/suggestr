import { Module } from '@nestjs/common';
import { ConfigModule, ConfigService } from '@nestjs/config';
import { createClient } from 'redis';
import { RedisService } from './redis.service';

@Module({
  providers: [
    RedisService,
    {
      provide: 'REDIS_CLIENT',
      useFactory: async (config: ConfigService) => {
        if (!config.get('REDIS_URL')) {
          throw new Error('REDIS_URL environment variable is not set');
        }

        const client = createClient({ url: config.get('REDIS_URL') });

        client.on('error', (err) => {
          console.error('Redis Client Error: ', err);
        });

        await client.connect();

        return client;
      },
      inject: [ConfigService],
    },
  ],
  imports: [ConfigModule],
  exports: [RedisService],
})
export class RedisModule {}
