import { Inject, Injectable, OnModuleDestroy } from '@nestjs/common';
import { RedisClientType } from 'redis';

@Injectable()
export class RedisService implements OnModuleDestroy {
  constructor(
    @Inject('REDIS_CLIENT') public readonly client: RedisClientType,
  ) {}

  async onModuleDestroy() {
    if (this.client) {
      await this.client.quit();
    }
  }
}
