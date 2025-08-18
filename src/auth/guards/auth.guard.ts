import {
  CanActivate,
  ExecutionContext,
  Injectable,
  UnauthorizedException,
} from '@nestjs/common';
import { Request } from 'express';
import { Reflector } from '@nestjs/core';
import { JsonWebTokenError, JwtService, TokenExpiredError } from '@nestjs/jwt';
import { ConfigService } from '@nestjs/config';

@Injectable()
export class AuthGuard implements CanActivate {
  constructor(
    private readonly config: ConfigService,
    private readonly jwt: JwtService,
    private readonly reflector: Reflector,
  ) {}

  async canActivate(context: ExecutionContext): Promise<boolean> {
    try {
      const req: Request = context.switchToHttp().getRequest();

      const header = req.headers.authorization;

      if (!header) {
        throw new UnauthorizedException('User unauthorized');
      }

      const bearer = header.split(' ')[0];
      const token = header.split(' ')[1];

      if (bearer !== 'Bearer' || !token) {
        throw new UnauthorizedException('User unauthorized');
      }

      const jwt = await this.jwt.verifyAsync(token, {
        secret: this.config.get('JWT_SECRET'),
      });
      if (!jwt) {
        throw new UnauthorizedException('User unauthorized');
      }

      req.user = jwt;

      return true;
    } catch (err) {
      if (err instanceof TokenExpiredError) {
        throw new UnauthorizedException('Token expired');
      }
      if (err instanceof JsonWebTokenError) {
        throw new UnauthorizedException('Malformed JWT');
      }

      throw err;
    }
  }
}
